package preview

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Location struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

var (
	errNoEditor       = errors.New("no editor is connected; see “Editor link” in README.md")
	errTooManyEditors = errors.New("too many editors are connected")
)

type EditorsConfig struct {
	Patience time.Duration
	Most     int
}

type Editors struct {
	patience   time.Duration
	most       int
	mu         sync.Mutex
	connected  map[string]*editor
	uses       int
	leaving    *time.Timer
	unattended chan struct{}
	announce   func()
}

type editor struct {
	jumps   chan Location
	lastUse int
}

func NewEditors(cfg *EditorsConfig) *Editors {
	editors := &Editors{patience: cfg.Patience, most: cfg.Most, connected: map[string]*editor{}, unattended: make(chan struct{})}
	editors.announce = sync.OnceFunc(func() { close(editors.unattended) })
	editors.leaving = time.AfterFunc(cfg.Patience, editors.announce)
	return editors
}

func (e *Editors) Unattended() <-chan struct{} { return e.unattended }

func (e *Editors) Connect(id string) (jumps <-chan Location, disconnect func(), err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, returning := e.connected[id]; !returning && len(e.connected) == e.most {
		return nil, nil, errTooManyEditors
	}
	e.leaving.Stop()
	arrived := &editor{jumps: make(chan Location, 1)}
	e.connected[id] = arrived
	e.touch(arrived)
	return arrived.jumps, func() { e.disconnect(id, arrived) }, nil
}

func (e *Editors) disconnect(id string, left *editor) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.connected[id] == left {
		delete(e.connected, id)
	}
	if len(e.connected) == 0 {
		e.leaving.Reset(e.patience)
	}
}

func (e *Editors) Used(id string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	active, known := e.connected[id]
	if !known {
		return fmt.Errorf("editor %q is not connected", id)
	}
	e.touch(active)
	return nil
}

func (e *Editors) Jump(location Location) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	var latest *editor
	for _, candidate := range e.connected {
		if latest == nil || candidate.lastUse > latest.lastUse {
			latest = candidate
		}
	}
	if latest == nil {
		return errNoEditor
	}
	sendLatest(latest.jumps, location)
	return nil
}

func (e *Editors) touch(active *editor) {
	e.uses++
	active.lastUse = e.uses
}

// sendLatest never blocks: it replaces a value the receiver has not taken yet. Callers hold a lock.
func sendLatest[T any](channel chan T, value T) {
	select {
	case <-channel:
	default:
	}
	channel <- value
}
