package preview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var errOtherProgram = errors.New("another program is using the preview port")

type LauncherConfig struct {
	Address string
	Root    string
	Timeout time.Duration
	Retry   time.Duration
}

type LauncherDeps struct {
	HTTP  *http.Client
	Start func() error
}

type Launcher struct {
	address string
	root    string
	timeout time.Duration
	retry   time.Duration
	http    *http.Client
	start   func() error
}

func NewLauncher(cfg *LauncherConfig, deps *LauncherDeps) *Launcher {
	return &Launcher{address: cfg.Address, root: cfg.Root, timeout: cfg.Timeout, retry: cfg.Retry, http: deps.HTTP, start: deps.Start}
}

func (l *Launcher) Locate(ctx context.Context) (address string, err error) {
	running, err := l.Running(ctx)
	if running || err != nil {
		return l.address, err
	}
	if err := l.start(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, l.timeout)
	defer cancel()
	for {
		running, err := l.Running(ctx)
		if running || errors.Is(err, errOtherProgram) {
			return l.address, err
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("the preview did not start within %s", l.timeout)
		case <-time.After(l.retry):
		}
	}
}

func (l *Launcher) Running(ctx context.Context) (bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, l.address+"/__dev/identity", nil)
	if err != nil {
		return false, err
	}
	response, err := l.http.Do(request)
	if err != nil {
		return false, nil
	}
	defer response.Body.Close()
	var identity Identity
	if json.NewDecoder(response.Body).Decode(&identity) != nil || identity.Root != l.root {
		return false, errOtherProgram
	}
	return true, nil
}
