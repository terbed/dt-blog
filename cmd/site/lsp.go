package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"terbe.dev/site/internal/control"
	"terbe.dev/site/internal/lsp"
	"terbe.dev/site/internal/preview"
)

const (
	previewLog     = ".preview/editor-preview.log"
	startupTimeout = 30 * time.Second
	startupRetry   = 100 * time.Millisecond
	reconnectAfter = time.Second
)

func (site) ServeEditor(ctx context.Context) error {
	identity, err := thisPreview()
	if err != nil {
		return err
	}
	find := newControl(identity).Find
	launcher := newLauncher(find, "-attended")
	client := preview.NewClient(
		&preview.ClientConfig{ID: strconv.Itoa(os.Getpid()), RetryAfter: reconnectAfter, Timeout: requestTimeout},
		&preview.ClientDeps{HTTP: &http.Client{}, Locate: launcher.Locate, Find: find},
	)
	server := lsp.NewServer(&lsp.ServerConfig{Root: identity.Root}, &lsp.ServerDeps{Input: os.Stdin, Output: os.Stdout, Preview: client})

	ctx, stop := context.WithCancel(ctx)
	following := make(chan error, 1)
	go func() { following <- client.Follow(ctx, server) }()
	err = server.Serve(ctx)
	stop()
	return errors.Join(err, <-following)
}

func newLauncher(find func(ctx context.Context) (address string, err error), flags ...string) *control.Launcher {
	return control.NewLauncher(
		&control.LauncherConfig{Timeout: startupTimeout, Retry: startupRetry},
		&control.LauncherDeps{Find: find, Start: func() error { return startPreview(flags...) }},
	)
}

// startPreview puts the preview in its own session so that it outlives this editor and serves the next one.
func startPreview(flags ...string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(previewLog), 0o755); err != nil {
		return err
	}
	log, err := os.Create(previewLog)
	if err != nil {
		return err
	}
	defer log.Close()
	command := exec.Command(executable, append([]string{"dev", "-open=false"}, flags...)...)
	command.Stdout, command.Stderr = log, log
	command.SysProcAttr = ownSession
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
