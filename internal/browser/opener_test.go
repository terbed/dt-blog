package browser_test

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/browser"
)

type lines chan string

func (l lines) Write(line []byte) (int, error) {
	l <- string(line)
	return len(line), nil
}

func opener(t *testing.T, body string) (*browser.Opener, lines) {
	t.Helper()
	command := filepath.Join(t.TempDir(), "open")
	if err := os.WriteFile(command, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	logged := make(lines, 1)
	return browser.NewOpener(&browser.OpenerConfig{Command: command}, &browser.OpenerDeps{Log: slog.New(slog.NewTextHandler(logged, nil))}), logged
}

func TestOpeningDoesNotWaitForTheBrowserToClose(t *testing.T) {
	slow, _ := opener(t, "exec sleep 5")
	started := time.Now()
	if err := slow.Open("http://127.0.0.1/"); err != nil || time.Since(started) > 3*time.Second {
		t.Errorf("got %v after %s", err, time.Since(started))
	}
}

func TestABrowserThatDoesNotOpenIsLogged(t *testing.T) {
	failing, logged := opener(t, "exit 3")
	if err := failing.Open("http://127.0.0.1/a/"); err != nil {
		t.Fatal(err)
	}
	select {
	case line := <-logged:
		if !strings.Contains(line, "url=http://127.0.0.1/a/") || !strings.Contains(line, "exit status 3") {
			t.Errorf("got %s", line)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing was logged")
	}
}

func TestAMissingCommandIsAnError(t *testing.T) {
	missing := browser.NewOpener(&browser.OpenerConfig{Command: "no-such-opener"}, &browser.OpenerDeps{Log: slog.New(slog.DiscardHandler)})
	if err := missing.Open("http://127.0.0.1/"); err == nil {
		t.Error("opened with nothing")
	}
}
