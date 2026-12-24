package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"terbe.dev/site/internal/preview"
)

var (
	errNoneRunning = errors.New("this folder's preview has stopped; just dev starts it again")
	errRefused     = errors.New("the preview does not stop")
)

type Process struct {
	PID     int
	Command string
	Folder  string
}

type Processes interface {
	Listening(ctx context.Context, port int) (process Process, known bool)
}

type State interface {
	Load() (port int, found bool)
	Save(port int) error
	Remove() error
}

type Config struct {
	Root        string
	Build       string
	DefaultPort int
	Ports       int
	Patience    time.Duration
	Retry       time.Duration
}

type Deps struct {
	HTTP      *http.Client
	State     State
	Processes Processes
}

type Control struct {
	cfg  Config
	deps Deps
}

func NewControl(cfg *Config, deps *Deps) *Control { return &Control{cfg: *cfg, deps: *deps} }

// Claim has no Listener when this folder's preview already runs at Address.
type Claim struct {
	Listener net.Listener
	Port     int
	Address  string
	Notices  []string
}

func (c *Control) Claim(ctx context.Context, wanted int) (Claim, error) {
	own, running := c.own(ctx)
	moving := running && wanted != 0 && wanted != own.Port
	if running && !moving && own.Build == c.cfg.Build {
		notice := "this folder's preview is already running at " + addressOf(own.Port) + "; just down stops it"
		return Claim{Port: own.Port, Address: addressOf(own.Port), Notices: []string{notice}}, nil
	}
	var listener net.Listener
	var notices []string
	if moving {
		var err error
		if listener, err = c.listenOn(ctx, wanted); err != nil {
			return Claim{}, err
		}
	}
	if running {
		switch err := c.stop(ctx, own.Port); {
		case ctx.Err() != nil:
			return Claim{}, errors.Join(ctx.Err(), closeIf(listener))
		case err != nil:
			notices = append(notices, c.unstoppable(ctx, own.Port, own).Error())
		case moving:
			notices = append(notices, fmt.Sprintf("this folder's preview moves to port %d", wanted))
		default:
			notices = append(notices, "the code has changed since this folder's preview started, so a new one replaces it")
			listener, _ = listen(own.Port)
		}
	}
	if listener == nil && wanted != 0 {
		var err error
		if listener, err = c.listenOn(ctx, wanted); err != nil {
			return Claim{}, err
		}
	}
	if listener == nil {
		var err error
		if listener, err = c.listenNearby(); err != nil {
			return Claim{}, err
		}
		if port := portOf(listener); port != c.cfg.DefaultPort && len(notices) == 0 {
			notices = append(notices, fmt.Sprintf("port %d is in use by %s, so this preview takes port %d", c.cfg.DefaultPort, c.holder(ctx, c.cfg.DefaultPort), port))
		}
	}
	port := portOf(listener)
	if err := c.deps.State.Save(port); err != nil {
		return Claim{}, errors.Join(err, listener.Close())
	}
	claimed := &recorded{Listener: listener, close: sync.OnceValue(func() error { return c.release(listener) })}
	return Claim{Listener: claimed, Port: port, Address: addressOf(port), Notices: notices}, nil
}

func (c *Control) Find(ctx context.Context) (address string, err error) {
	own, running := c.own(ctx)
	if !running {
		return "", errNoneRunning
	}
	return addressOf(own.Port), nil
}

func (c *Control) Down(ctx context.Context, port int) (message string, err error) {
	if port == 0 {
		own, running := c.own(ctx)
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if !running {
			return "no preview is running for this folder", c.deps.State.Remove()
		}
		return "stopped this folder's preview at " + addressOf(own.Port), c.stopOrExplain(ctx, own.Port, own)
	}
	if !isListening(ctx, port) {
		return fmt.Sprintf("no preview is running on port %d", port), nil
	}
	found, _ := c.identify(ctx, port)
	return fmt.Sprintf("stopped the preview of %s on port %d", found.Root, port), c.stopOrExplain(ctx, port, found)
}

func (c *Control) stopOrExplain(ctx context.Context, port int, identity preview.Identity) error {
	err := errRefused
	if identity.Root != "" {
		err = c.stop(ctx, port)
	}
	if err == nil || ctx.Err() != nil {
		return ctx.Err()
	}
	return c.unstoppable(ctx, port, identity)
}

func (c *Control) own(ctx context.Context) (identity preview.Identity, running bool) {
	if port, found := c.deps.State.Load(); found {
		if identity, answers := c.identify(ctx, port); answers && identity.Root == c.cfg.Root {
			return identity, true
		}
	}
	identity, answers := c.identify(ctx, c.cfg.DefaultPort)
	return identity, answers && identity.Root == c.cfg.Root
}

func (c *Control) identify(ctx context.Context, port int) (identity preview.Identity, answers bool) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Patience)
	defer cancel()
	response, err := c.request(ctx, http.MethodGet, port, "/__dev/identity", "")
	if err != nil {
		return preview.Identity{}, false
	}
	defer response.Body.Close()
	if json.NewDecoder(response.Body).Decode(&identity) != nil || identity.Root == "" {
		return preview.Identity{}, false
	}
	identity.Port = port
	return identity, true
}

func (c *Control) stop(ctx context.Context, port int) error {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Patience)
	defer cancel()
	response, err := c.request(ctx, http.MethodPost, port, "/__dev/stop", "{}")
	if err != nil {
		return err
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return errRefused
	}
	for isListening(ctx, port) {
		select {
		case <-ctx.Done():
			return errRefused
		case <-time.After(c.cfg.Retry):
		}
	}
	return nil
}

func (c *Control) request(ctx context.Context, method string, port int, path, body string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, method, addressOf(port)+path, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	return c.deps.HTTP.Do(request)
}

func (c *Control) listenOn(ctx context.Context, port int) (net.Listener, error) {
	listener, err := listen(port)
	if errors.Is(err, syscall.EADDRINUSE) {
		return nil, fmt.Errorf("port %d is in use by %s; without -port, just dev finds a free one", port, c.holder(ctx, port))
	}
	if err != nil {
		return nil, fmt.Errorf("port %d cannot be used (%w); without -port, just dev finds a free one", port, reason(err))
	}
	return listener, nil
}

func (c *Control) listenNearby() (net.Listener, error) {
	last := c.cfg.DefaultPort + c.cfg.Ports - 1
	for port := c.cfg.DefaultPort; port <= last; port++ {
		if listener, err := listen(port); err == nil {
			return listener, nil
		}
	}
	return nil, fmt.Errorf("ports %d to %d are all in use; choose another: just dev -port %d", c.cfg.DefaultPort, last, last+1)
}

func (c *Control) holder(ctx context.Context, port int) string {
	process, known := c.deps.Processes.Listening(ctx, port)
	identity, answers := c.identify(ctx, port)
	switch {
	case answers && known:
		return fmt.Sprintf("the preview of %s (pid %d)", identity.Root, process.PID)
	case answers && identity.PID != 0:
		return fmt.Sprintf("the preview of %s (pid %d)", identity.Root, identity.PID)
	case answers:
		return "the preview of " + identity.Root
	case known:
		return process.String()
	default:
		return "another program"
	}
}

func (c *Control) unstoppable(ctx context.Context, port int, identity preview.Identity) error {
	process, known := c.deps.Processes.Listening(ctx, port)
	held, remedy := "another program", "quit that program"
	switch {
	case known:
		held, remedy = process.String(), fmt.Sprintf("kill %d", process.PID)
	case identity.Root != "":
		held, remedy = "the preview of "+identity.Root, "press Ctrl+C where it runs"
	}
	return fmt.Errorf("port %d is held by %s, which this command cannot stop. To stop it: %s", port, held, remedy)
}

func (p Process) String() string {
	details := p.Command
	if p.Folder != "" {
		details += ", in " + p.Folder
	}
	return fmt.Sprintf("pid %d (%s)", p.PID, details)
}

// Only the first Close counts: by the second, the next preview may have the same port and have written it down.
type recorded struct {
	net.Listener
	close func() error
}

func (r *recorded) Close() error { return r.close() }

// release forgets the port before it frees it, so that it never removes what the next preview wrote.
func (c *Control) release(listener net.Listener) error {
	port, found := c.deps.State.Load()
	if found && port == portOf(listener) {
		return errors.Join(c.deps.State.Remove(), listener.Close())
	}
	return listener.Close()
}

func listen(port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
}

func isListening(ctx context.Context, port int) bool {
	connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return !errors.Is(err, syscall.ECONNREFUSED)
	}
	_ = connection.Close()
	return true
}

func reason(err error) error {
	var number syscall.Errno
	if errors.As(err, &number) {
		return number
	}
	return err
}

func closeIf(listener net.Listener) error {
	if listener == nil {
		return nil
	}
	return listener.Close()
}

func portOf(listener net.Listener) int { return listener.Addr().(*net.TCPAddr).Port }

func addressOf(port int) string { return "http://127.0.0.1:" + strconv.Itoa(port) }
