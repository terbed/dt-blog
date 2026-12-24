package preview

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/generator"
)

//go:embed live.js
var liveScript []byte

const (
	headerTimeout    = 5 * time.Second
	shutdownPatience = time.Second
)

type Generator interface {
	Generate(ctx context.Context) (generator.Output, error)
}

type ServerConfig struct {
	Identity     Identity
	MostBrowsers int
}

type ServerDeps struct {
	Generator   Generator
	Editors     *Editors
	OpenBrowser func(url string) error
	Log         *slog.Logger
}

type Server struct {
	identity    Identity
	most        int
	generator   Generator
	editors     *Editors
	openBrowser func(url string) error
	log         *slog.Logger
	routes      *http.ServeMux
	mu          sync.RWMutex
	output      generator.Output
	state       State
	browsers    map[chan State]bool
	stopping    chan struct{}
	stop        func()
}

type State struct {
	Revision int     `json:"revision"`
	Error    string  `json:"error,omitempty"`
	Show     *Target `json:"show,omitempty"`
}

type Target struct {
	Path string `json:"path"`
	Line int    `json:"line"`
}

func NewServer(cfg *ServerConfig, deps *ServerDeps) *Server {
	server := &Server{
		identity: cfg.Identity, most: cfg.MostBrowsers, generator: deps.Generator, editors: deps.Editors, openBrowser: deps.OpenBrowser, log: deps.Log,
		browsers: map[chan State]bool{}, routes: http.NewServeMux(), stopping: make(chan struct{}),
	}
	server.stop = sync.OnceFunc(func() { close(server.stopping) })
	server.routes.HandleFunc("GET /__dev/live.js", server.serveScript)
	server.routes.HandleFunc("GET /__dev/events", server.streamStates)
	server.routes.HandleFunc("GET /__dev/identity", server.identify)
	server.routes.HandleFunc("GET /__dev/editor", server.streamJumps)
	server.routes.HandleFunc("POST /__dev/show", server.show)
	server.routes.HandleFunc("POST /__dev/edit", server.edit)
	server.routes.HandleFunc("POST /__dev/stop", server.acceptStop)
	server.routes.HandleFunc("GET /", server.servePage)
	return server
}

func (s *Server) Stop() { s.stop() }

// Serve ends open streams before it closes connections, so that editors learn the preview was stopped and do not start another.
func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	web := &http.Server{Handler: s, ReadHeaderTimeout: headerTimeout}
	served := make(chan error, 1)
	go func() { served <- web.Serve(listener) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	case <-s.stopping:
	}
	s.Stop()
	patience, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownPatience)
	defer cancel()
	err := web.Shutdown(patience)
	if errors.Is(err, context.DeadlineExceeded) {
		err = web.Close()
	}
	<-served
	return err
}

func (s *Server) Rebuild(ctx context.Context, changes []Change) {
	output, err := s.generator.Generate(ctx)
	if ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Show = nil
	if err != nil {
		s.log.Error("the preview keeps the last good build", "error", err)
		s.state.Error = err.Error()
		s.publish(s.state)
		return
	}
	s.output = output
	s.state = State{Revision: s.state.Revision + 1}
	update := s.state
	for _, change := range changes {
		if page, found := output.PageOf[change.File]; found {
			update.Show = &Target{Path: page, Line: change.Line}
			break
		}
	}
	s.publish(update)
}

func (s *Server) publish(state State) {
	for browser := range s.browsers {
		sendLatest(browser, state)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r.Host) {
		http.Error(w, "this preview only answers on this machine", http.StatusForbidden)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/__dev/") && !isOwnRequest(r) {
		http.Error(w, "this preview only takes requests from its own pages and editors", http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	s.routes.ServeHTTP(w, r)
}

func isLoopback(host string) bool {
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		name = host
	}
	address := net.ParseIP(name)
	return name == "localhost" || address != nil && address.IsLoopback()
}

// Browsers send at least one of these headers with a request that another site makes; editors send neither.
func isOwnRequest(r *http.Request) bool {
	origin, site := r.Header.Get("Origin"), r.Header.Get("Sec-Fetch-Site")
	return (origin == "" || origin == "http://"+r.Host) && (site == "" || site == "same-origin" || site == "none")
}

func (s *Server) serveScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(liveScript)
}

func (s *Server) servePage(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	output, state := s.output, s.state
	s.mu.RUnlock()

	name := r.URL.Path
	if strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	status := http.StatusOK
	data, found := output.Files[name]
	if _, isFolder := output.Files[name+"/index.html"]; !found && isFolder {
		http.Redirect(w, r, r.URL.Path+"/", http.StatusFound)
		return
	}
	if !found {
		name, status = "/404.html", http.StatusNotFound
		data = output.Files[name]
	}
	if len(output.Files) == 0 {
		status = http.StatusServiceUnavailable
		data = []byte("<!doctype html><title>Preview</title><body><pre>" + html.EscapeString(state.Error) + "</pre></body>")
	}
	w.Header().Set("Content-Type", contentType(name))
	if strings.HasPrefix(name, "/assets/") {
		w.Header().Set("Access-Control-Allow-Origin", blog.GiscusOrigin)
	}
	if path.Ext(name) == ".html" {
		script := fmt.Sprintf(`<script src="/__dev/live.js" data-revision="%d"></script></body>`, state.Revision)
		data = bytes.Replace(data, []byte("</body>"), []byte(script), 1)
	}
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

func contentType(name string) string {
	switch path.Ext(name) {
	case ".md", ".txt", "":
		return "text/plain; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".woff2":
		return "font/woff2"
	default:
		return mime.TypeByExtension(path.Ext(name))
	}
}
