package processes_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"terbe.dev/site/internal/control"
	"terbe.dev/site/internal/processes"
)

func lookup(t *testing.T, lsof, ps string) *processes.Lookup {
	t.Helper()
	folder := t.TempDir()
	cfg := &processes.LookupConfig{Lsof: filepath.Join(folder, "lsof"), Ps: filepath.Join(folder, "ps"), Timeout: 5 * time.Second}
	if err := os.WriteFile(cfg.Lsof, []byte("#!/bin/sh\n"+lsof+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.Ps, []byte("#!/bin/sh\n"+ps+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return processes.NewLookup(cfg)
}

func TestTheListenerIsNamedWithItsFolder(t *testing.T) {
	process, known := lookup(t, `case "$*" in *cwd*) printf 'p42\nfcwd\nn/some where\n';; *:8803*LISTEN*) printf 'p42\nf5\n';; esac`, "echo '.preview/site dev'").Listening(t.Context(), 8803)
	if !known || process != (control.Process{PID: 42, Command: ".preview/site dev", Folder: "/some where"}) {
		t.Errorf("got %+v, %v", process, known)
	}
}

func TestAProcessIsUsefulWithoutItsFolder(t *testing.T) {
	process, known := lookup(t, `case "$*" in *cwd*) exit 1;; *) echo p42;; esac`, "echo server").Listening(t.Context(), 8803)
	if !known || process != (control.Process{PID: 42, Command: "server"}) {
		t.Errorf("got %+v, %v", process, known)
	}
}

func TestAnUnknownListenerIsNotAnError(t *testing.T) {
	t.Run("when lsof finds none", func(t *testing.T) {
		if process, known := lookup(t, "exit 1", "").Listening(t.Context(), 8803); known {
			t.Errorf("got %+v", process)
		}
	})
	t.Run("when there is no lsof", func(t *testing.T) {
		missing := processes.NewLookup(&processes.LookupConfig{Lsof: "no-such-lsof", Ps: "no-such-ps", Timeout: time.Second})
		if process, known := missing.Listening(t.Context(), 8803); known {
			t.Errorf("got %+v", process)
		}
	})
}
