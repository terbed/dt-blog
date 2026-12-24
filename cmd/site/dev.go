package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"terbe.dev/site/internal/browser"
	"terbe.dev/site/internal/cli"
	"terbe.dev/site/internal/control"
	"terbe.dev/site/internal/cvpdf"
	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/preview"
	"terbe.dev/site/internal/processes"
)

const (
	pollInterval    = 150 * time.Millisecond
	editorPatience  = 10 * time.Second
	requestTimeout  = 5 * time.Second
	mostConnections = 64
	answerTimeout   = 3 * time.Second
	lookupTimeout   = 2 * time.Second
	defaultPort     = 8803
	portsToTry      = 10
	previewPort     = ".preview/port"
	stopRetry       = 20 * time.Millisecond
)

func (site) Dev(ctx context.Context, options cli.DevOptions) error {
	identity, err := thisPreview()
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	opener := browser.NewOpener(&browser.OpenerConfig{Command: openCommand()}, &browser.OpenerDeps{Log: log})
	claim, err := newControl(identity).Claim(ctx, options.Port)
	if err != nil {
		return err
	}
	for _, notice := range claim.Notices {
		fmt.Println(notice)
	}
	if claim.Listener == nil {
		if options.Open {
			return opener.Open(claim.Address)
		}
		return nil
	}
	defer claim.Listener.Close()
	identity.Port = claim.Port

	if err := printTypstNotice(ctx); err != nil {
		return err
	}
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: editorPatience, Most: mostConnections})
	server := preview.NewServer(&preview.ServerConfig{Identity: identity, MostBrowsers: mostConnections}, &preview.ServerDeps{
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
	var workers sync.WaitGroup
	workers.Go(func() { watcher.Run(ctx, server.Rebuild) })
	if options.Attended {
		workers.Go(func() {
			select {
			case <-ctx.Done():
			case <-editors.Unattended():
				stop()
			}
		})
	}
	fmt.Println("preview at " + claim.Address + "; Ctrl+C or just down stops it")
	if options.Open {
		if err := opener.Open(claim.Address); err != nil {
			log.Warn("the browser did not open", "error", err)
		}
	}
	err = server.Serve(ctx, claim.Listener)
	stop()
	workers.Wait()
	fmt.Println("preview stopped")
	return err
}

func (site) Down(ctx context.Context, port int) (message string, err error) {
	identity, err := thisPreview()
	if err != nil {
		return "", err
	}
	return newControl(identity).Down(ctx, port)
}

func newControl(identity preview.Identity) *control.Control {
	return control.NewControl(
		&control.Config{
			Root: identity.Root, Build: identity.Build, DefaultPort: defaultPort, Ports: portsToTry, Patience: answerTimeout, Retry: stopRetry,
		},
		&control.Deps{
			HTTP:      &http.Client{},
			State:     control.NewStateFile(&control.StateFileConfig{Path: previewPort}),
			Processes: processes.NewLookup(&processes.LookupConfig{Lsof: "lsof", Ps: "ps", Timeout: lookupTimeout}),
		},
	)
}

func thisPreview() (preview.Identity, error) {
	folder, err := os.Getwd()
	if err != nil {
		return preview.Identity{}, err
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return preview.Identity{}, err
	}
	executable, err := os.Executable()
	if err != nil {
		return preview.Identity{}, err
	}
	program, err := os.ReadFile(executable)
	if err != nil {
		return preview.Identity{}, err
	}
	return preview.Identity{Root: root, Build: fmt.Sprintf("%x", sha256.Sum256(program)), PID: os.Getpid()}, nil
}

func openCommand() string {
	if runtime.GOOS == "darwin" {
		return "open"
	}
	return "xdg-open"
}
