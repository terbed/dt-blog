package control

import (
	"context"
	"fmt"
	"time"
)

type LauncherConfig struct {
	Timeout time.Duration
	Retry   time.Duration
}

type LauncherDeps struct {
	Find  func(ctx context.Context) (address string, err error)
	Start func() error
}

type Launcher struct {
	timeout time.Duration
	retry   time.Duration
	find    func(ctx context.Context) (string, error)
	start   func() error
}

func NewLauncher(cfg *LauncherConfig, deps *LauncherDeps) *Launcher {
	return &Launcher{timeout: cfg.Timeout, retry: cfg.Retry, find: deps.Find, start: deps.Start}
}

func (l *Launcher) Locate(ctx context.Context) (address string, err error) {
	if address, err := l.find(ctx); err == nil {
		return address, nil
	}
	if err := l.start(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, l.timeout)
	defer cancel()
	for {
		if address, err := l.find(ctx); err == nil {
			return address, nil
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("the preview did not start within %s; .preview/editor-preview.log says why", l.timeout)
		case <-time.After(l.retry):
		}
	}
}
