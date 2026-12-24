package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	"terbe.dev/site/internal/browser"
	"terbe.dev/site/internal/cli"
	"terbe.dev/site/internal/cvpdf"
	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/preview"
)

const (
	pollInterval    = 150 * time.Millisecond
	editorPatience  = 10 * time.Second
	requestTimeout  = 5 * time.Second
	mostConnections = 64
)

func (site) Dev(ctx context.Context, options cli.DevOptions) error {
	root, err := checkout()
	if err != nil {
		return err
	}
	address := addressOf(options.Port)
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	opener := browser.NewOpener(&browser.OpenerConfig{Command: openCommand()}, &browser.OpenerDeps{Log: log})
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(options.Port)))
	if err != nil {
		if running, _ := newLauncher(address, root, nil).Running(ctx); running {
			fmt.Println("already running at " + address)
			if options.Open {
				return opener.Open(address)
			}
			return nil
		}
		return fmt.Errorf("%w; try: just dev -port %d", err, options.Port+1)
	}

	if err := printTypstNotice(ctx); err != nil {
		return err
	}
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: editorPatience, Most: mostConnections})
	server := preview.NewServer(&preview.ServerConfig{Root: root, MostBrowsers: mostConnections}, &preview.ServerDeps{
		Generator: newGenerator(&generator.Config{Preview: true}, cvpdf.NewRenderer()),
		Editors:   editors, OpenBrowser: opener.Open, Log: log,
	})
	watcher := preview.NewWatcher(
		&preview.WatcherConfig{Folders: []string{contentFolder, templateFolder, assetFolder}, Interval: pollInterval},
		&preview.WatcherDeps{Files: os.DirFS("."), Log: log},
	)

	server.Rebuild(ctx, nil)

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	web := &http.Server{Handler: server, ReadHeaderTimeout: requestTimeout}
	var workers sync.WaitGroup
	workers.Go(func() { watcher.Run(ctx, server.Rebuild) })
	workers.Go(func() {
		var unattended <-chan struct{}
		if options.Attended {
			unattended = editors.Unattended()
		}
		select {
		case <-ctx.Done():
		case <-unattended:
		}
		_ = web.Close()
	})
	fmt.Println("preview at " + address + ", Ctrl+C stops it")
	if options.Open {
		if err := opener.Open(address); err != nil {
			log.Warn("the browser did not open", "error", err)
		}
	}
	err = web.Serve(listener)
	stop()
	workers.Wait()
	fmt.Println("preview stopped")
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func checkout() (string, error) {
	folder, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(folder)
}

func addressOf(port int) string { return "http://127.0.0.1:" + strconv.Itoa(port) }

func openCommand() string {
	if runtime.GOOS == "darwin" {
		return "open"
	}
	return "xdg-open"
}
