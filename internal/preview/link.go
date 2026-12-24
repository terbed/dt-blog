package preview

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	heartbeat = 15 * time.Second
	stopEvent = "event: stop"
)

type Identity struct {
	Root  string `json:"root"`
	Build string `json:"build"`
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
}

func (s *Server) identify(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.identity)
}

func (s *Server) streamStates(w http.ResponseWriter, r *http.Request) {
	states := make(chan State, 1)
	s.mu.Lock()
	if len(s.browsers) == s.most {
		s.mu.Unlock()
		http.Error(w, "too many pages are open", http.StatusServiceUnavailable)
		return
	}
	s.browsers[states] = true
	states <- s.state
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.browsers, states)
	}()
	stream(w, r, states, s.stopping)
}

func (s *Server) streamJumps(w http.ResponseWriter, r *http.Request) {
	jumps, disconnect, err := s.editors.Connect(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	defer disconnect()
	stream(w, r, jumps, s.stopping)
}

func stream[T any](w http.ResponseWriter, r *http.Request, updates <-chan T, stopping <-chan struct{}) {
	response := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	alive := time.NewTicker(heartbeat)
	defer alive.Stop()
	if response.Flush() != nil {
		return
	}
	for {
		message := ": alive\n\n"
		select {
		case <-r.Context().Done():
			return
		case <-stopping:
			_, _ = fmt.Fprint(w, stopEvent+"\n\n")
			return
		case update := <-updates:
			data, err := json.Marshal(update)
			if err != nil {
				return
			}
			message = "data: " + string(data) + "\n\n"
		case <-alive.C:
		}
		if _, err := fmt.Fprint(w, message); err != nil || response.Flush() != nil {
			return
		}
	}
}

func (s *Server) show(w http.ResponseWriter, r *http.Request) {
	respond(w, r, func(location Location) error {
		if err := s.editors.Used(r.URL.Query().Get("id")); err != nil {
			return err
		}
		page, err := s.showInBrowser(location)
		if err != nil || page == "" {
			return err
		}
		return s.openBrowser("http://" + r.Host + page)
	})
}

// showInBrowser returns the page to open when no browser shows the preview yet. Opening it
// is left to the caller, because the browser needs the lock to be served.
func (s *Server) showInBrowser(location Location) (unopened string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	page, found := s.output.PageOf[location.File]
	if !found {
		return "", fmt.Errorf("%s has no page in the preview", location.File)
	}
	if len(s.browsers) == 0 {
		return page + "?" + url.Values{"line": {strconv.Itoa(location.Line)}}.Encode(), nil
	}
	update := s.state
	update.Show = &Target{Path: page, Line: location.Line}
	s.publish(update)
	return "", nil
}

func (s *Server) edit(w http.ResponseWriter, r *http.Request) {
	respond(w, r, func(clicked Target) error {
		s.mu.RLock()
		defer s.mu.RUnlock()
		for file, page := range s.output.PageOf {
			if page == clicked.Path {
				return s.editors.Jump(Location{File: file, Line: clicked.Line})
			}
		}
		return fmt.Errorf("%s is not written in Markdown", clicked.Path)
	})
}

func (s *Server) acceptStop(w http.ResponseWriter, r *http.Request) {
	respond(w, r, func(struct{}) error {
		s.Stop()
		return nil
	})
}

// respond accepts only JSON: other sites cannot send it here without a preflight this server never grants.
func respond[T any](w http.ResponseWriter, r *http.Request, act func(T) error) {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "send JSON", http.StatusUnsupportedMediaType)
		return
	}
	var body T
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := act(body); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
