package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/browser"
	"terbe.dev/site/internal/control"
	"terbe.dev/site/internal/writing"
)

const (
	pageTimeout = 5 * time.Second
	pageRetry   = 50 * time.Millisecond
)

func (site) Write(ctx context.Context, section blog.Section, wanted string) error {
	identity, err := thisPreview()
	if err != nil {
		return err
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	return writing.NewDesk(
		&writing.DeskConfig{Root: root, Editor: strings.TrimSpace(cmp.Or(os.Getenv("VISUAL"), os.Getenv("EDITOR")))},
		&writing.DeskDeps{
			Files:       os.DirFS("."),
			Drafts:      newScaffold(),
			Locate:      newLauncher(newControl(identity).Find).Locate,
			AwaitPage:   control.NewPages(&control.PagesConfig{Timeout: pageTimeout, Retry: pageRetry}, &control.PagesDeps{HTTP: &http.Client{}}).Await,
			OpenBrowser: browser.NewOpener(&browser.OpenerConfig{Command: openCommand()}, &browser.OpenerDeps{Log: log}).Open,
			Edit:        becomeEditor,
			Output:      os.Stdout,
		},
	).Write(ctx, section, wanted)
}

// becomeEditor replaces this process, so that the editor owns the terminal and its Ctrl+C.
func becomeEditor(editor, file string) error {
	command := append(strings.Fields(editor), file)
	program, err := exec.LookPath(command[0])
	if err != nil {
		return fmt.Errorf("the editor %q is not installed; correct $VISUAL or $EDITOR, or open %s yourself", command[0], file)
	}
	err = syscall.Exec(program, command, os.Environ())
	return fmt.Errorf("the editor %q does not start (%w); correct $VISUAL or $EDITOR, or open %s yourself", editor, err, file)
}
