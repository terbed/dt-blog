package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"path/filepath"
	"sync"

	"terbe.dev/site/internal/preview"
)

const (
	showCommand     = "site.showInBrowser"
	showTitle       = "Show in browser"
	methodNotFound  = -32601
	invalidParams   = -32602
	warningSeverity = 2
	noSync          = 0
)

type Preview interface {
	Show(ctx context.Context, location preview.Location) error
}

type ServerConfig struct {
	Root string
}

type ServerDeps struct {
	Input   io.Reader
	Output  io.Writer
	Preview Preview
}

type Server struct {
	root    string
	conn    *conn
	preview Preview
	mu      sync.Mutex
	current string
}

func NewServer(cfg *ServerConfig, deps *ServerDeps) *Server {
	return &Server{root: cfg.Root, conn: newConn(deps.Input, deps.Output), preview: deps.Preview}
}

func (s *Server) Serve(ctx context.Context) error {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	incoming := make(chan delivery)
	go s.receive(ctx, incoming)
	for {
		var next delivery
		select {
		case <-ctx.Done():
			return nil
		case next = <-incoming:
		}
		received, err := next.message, next.err
		if errors.Is(err, io.EOF) || err == nil && received.Method == "exit" {
			return nil
		}
		if err != nil {
			return err
		}
		if err := s.handle(ctx, received); err != nil {
			return err
		}
	}
}

type delivery struct {
	message message
	err     error
}

// receive can outlive Serve by one read: nothing interrupts a read from standard input, so it ends with the input.
func (s *Server) receive(ctx context.Context, incoming chan<- delivery) {
	for {
		received, err := s.conn.read()
		select {
		case <-ctx.Done():
			return
		case incoming <- delivery{message: received, err: err}:
		}
		if err != nil {
			return
		}
	}
}

func (s *Server) handle(ctx context.Context, received message) error {
	switch received.Method {
	case "initialize":
		return s.conn.reply(received.ID, map[string]any{
			"serverInfo": map[string]string{"name": "site"},
			"capabilities": map[string]any{
				"textDocumentSync":       map[string]any{"openClose": true, "change": noSync},
				"codeActionProvider":     true,
				"executeCommandProvider": map[string]any{"commands": []string{showCommand}},
			},
		})
	case "shutdown":
		return s.conn.reply(received.ID, nil)
	case "textDocument/didOpen":
		return s.opened(ctx, received)
	case "textDocument/codeAction":
		return s.offerActions(received)
	case "workspace/executeCommand":
		return s.execute(ctx, received)
	default:
		if received.isRequest() {
			return s.conn.refuse(received.ID, methodNotFound, received.Method+" is not supported")
		}
		return nil
	}
}

type documentParams struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Range struct {
		Start struct {
			Line int `json:"line"`
		} `json:"start"`
	} `json:"range"`
}

func (s *Server) opened(ctx context.Context, received message) error {
	var params documentParams
	if err := json.Unmarshal(received.Params, &params); err != nil {
		return err
	}
	file, inside := s.file(params.TextDocument.URI)
	if !inside {
		return nil
	}
	s.mu.Lock()
	s.current = file
	s.mu.Unlock()
	s.ShowCurrent(ctx)
	return nil
}

// ShowCurrent is a courtesy, not a command: a file without a page, or a preview still starting, is no reason to complain.
func (s *Server) ShowCurrent(ctx context.Context) {
	s.mu.Lock()
	file := s.current
	s.mu.Unlock()
	if file != "" {
		_ = s.preview.Show(ctx, preview.Location{File: file, Line: 1})
	}
}

func (s *Server) offerActions(received message) error {
	var params documentParams
	if err := json.Unmarshal(received.Params, &params); err != nil {
		return s.conn.refuse(received.ID, invalidParams, err.Error())
	}
	file, inside := s.file(params.TextDocument.URI)
	if !inside {
		return s.conn.reply(received.ID, []any{})
	}
	return s.conn.reply(received.ID, []any{map[string]any{
		"title": showTitle,
		"command": map[string]any{
			"title": showTitle, "command": showCommand,
			"arguments": []preview.Location{{File: file, Line: params.Range.Start.Line + 1}},
		},
	}})
}

func (s *Server) execute(ctx context.Context, received message) error {
	var params struct {
		Command   string             `json:"command"`
		Arguments []preview.Location `json:"arguments"`
	}
	if err := json.Unmarshal(received.Params, &params); err != nil || params.Command != showCommand || len(params.Arguments) != 1 {
		return s.conn.refuse(received.ID, invalidParams, "expected "+showCommand+" with one location")
	}
	if err := s.preview.Show(ctx, params.Arguments[0]); err != nil {
		return errors.Join(s.conn.reply(received.ID, nil), s.Warn(err))
	}
	return s.conn.reply(received.ID, nil)
}

func (s *Server) Jump(location preview.Location) error {
	start := map[string]int{"line": location.Line - 1, "character": 0}
	return s.conn.request("window/showDocument", map[string]any{
		"uri":       (&url.URL{Scheme: "file", Path: filepath.Join(s.root, filepath.FromSlash(location.File))}).String(),
		"takeFocus": true,
		"selection": map[string]any{"start": start, "end": start},
	})
}

func (s *Server) Warn(problem error) error {
	return s.conn.notify("window/showMessage", map[string]any{"type": warningSeverity, "message": "preview: " + problem.Error()})
}

func (s *Server) file(uri string) (name string, inside bool) {
	parsed, err := url.Parse(uri)
	if err != nil || parsed.Scheme != "file" {
		return "", false
	}
	path := parsed.Path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	relative, err := filepath.Rel(s.root, path)
	if err != nil || !filepath.IsLocal(relative) {
		return "", false
	}
	return filepath.ToSlash(relative), true
}
