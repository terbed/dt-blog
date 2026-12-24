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

	"terbe.dev/site/internal/lsp"
	"terbe.dev/site/internal/preview"
)

const (
	previewLog     = ".preview/editor-preview.log"
	startupTimeout = 30 * time.Second
	startupRetry   = 100 * time.Millisecond
	reconnectAfter = time.Second
)

func (site) ServeEditor(ctx context.Context, port int) error {
	root, err := checkout()
	if err != nil {
		return err
	}
	launcher := newLauncher(addressOf(port), root, func() error { return startPreview(port) })
	client := preview.NewClient(
		&preview.ClientConfig{ID: strconv.Itoa(os.Getpid()), RetryAfter: reconnectAfter, Timeout: requestTimeout},
		&preview.ClientDeps{HTTP: &http.Client{}, Locate: launcher.Locate},
	)
	server := lsp.NewServer(&lsp.ServerConfig{Root: root}, &lsp.ServerDeps{Input: os.Stdin, Output: os.Stdout, Preview: client})

	ctx, stop := context.WithCancel(ctx)
	following := make(chan error, 1)
	go func() { following <- client.Follow(ctx, server) }()
	err = server.Serve(ctx)
	stop()
	return errors.Join(err, <-following)
}

func newLauncher(address, root string, start func() error) *preview.Launcher {
	return preview.NewLauncher(
		&preview.LauncherConfig{Address: address, Root: root, Timeout: startupTimeout, Retry: startupRetry},
		&preview.LauncherDeps{HTTP: &http.Client{Timeout: requestTimeout}, Start: start},
	)
}

// startPreview puts the preview in its own session so that it outlives this editor and serves the next one.
func startPreview(port int) error {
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
	command := exec.Command(executable, "dev", "-attended", "-open=false", "-port", strconv.Itoa(port))
	command.Stdout, command.Stderr = log, log
	command.SysProcAttr = ownSession
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}
