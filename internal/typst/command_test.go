package typst_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"terbe.dev/site/internal/typst"
)

func script(t *testing.T, body string) *typst.Command {
	t.Helper()
	path := filepath.Join(t.TempDir(), "typst")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return typst.NewCommand(&typst.CommandConfig{Binary: path, Timeout: 5 * time.Second})
}

func TestTheCommandSeparatesPageAndDiagnostics(t *testing.T) {
	page, diagnostics, err := script(t, "cat; echo wrong >&2; exit 1").Compile(t.Context(), "text")
	if page != "text" || diagnostics != "wrong\n" || err == nil {
		t.Errorf("got %q, %q, %v", page, diagnostics, err)
	}
}

func TestTheVersionIsTheSecondWord(t *testing.T) {
	if version, err := script(t, "echo 'typst 0.15.1 (unknown commit)'").Version(t.Context()); version != "0.15.1" || err != nil {
		t.Errorf("got %q, %v", version, err)
	}
}

func TestAStoppedCommandDoesNotOutliveItsCaller(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	time.AfterFunc(50*time.Millisecond, stop)
	started := time.Now()
	_, _, err := script(t, "sleep 4").Compile(ctx, "text")
	if !errors.Is(err, context.Canceled) || time.Since(started) > 3*time.Second {
		t.Errorf("got %v after %s", err, time.Since(started))
	}
}

func TestAMissingCommandIsSaidPlainly(t *testing.T) {
	_, err := typst.NewCommand(&typst.CommandConfig{Binary: "no-such-typst", Timeout: time.Second}).Version(t.Context())
	assertFails(t, err, "the no-such-typst command is not installed")
}
