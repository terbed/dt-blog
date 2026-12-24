package control_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/control"
	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/preview"
)

type press struct{}

func (press) Generate(context.Context) (generator.Output, error) { return generator.Output{}, nil }

type system struct {
	process control.Process
	known   bool
}

func (s system) Listening(context.Context, int) (control.Process, bool) { return s.process, s.known }

type folder struct {
	root        string
	state       string
	defaultPort int
	system      system
}

func newFolder(t *testing.T, defaultPort int) *folder {
	t.Helper()
	root := t.TempDir()
	return &folder{root: root, state: filepath.Join(root, ".preview", "port"), defaultPort: defaultPort}
}

func (f *folder) control(build string) *control.Control {
	return control.NewControl(
		&control.Config{Root: f.root, Build: build, DefaultPort: f.defaultPort, Ports: 10, Patience: time.Second, Retry: 5 * time.Millisecond},
		&control.Deps{HTTP: &http.Client{}, State: control.NewStateFile(&control.StateFileConfig{Path: f.state}), Processes: f.system},
	)
}

func (f *folder) dev(t *testing.T, build string, port int) (claim control.Claim, served <-chan error) {
	t.Helper()
	claim, err := f.control(build).Claim(t.Context(), port)
	if err != nil {
		t.Fatal(err)
	}
	if claim.Listener == nil {
		return claim, nil
	}
	server := preview.NewServer(
		&preview.ServerConfig{Identity: preview.Identity{Root: f.root, Build: build, PID: 7, Port: claim.Port}, MostBrowsers: 1},
		&preview.ServerDeps{Generator: press{}, Editors: preview.NewEditors(&preview.EditorsConfig{Patience: time.Hour, Most: 1}), Log: slog.New(slog.DiscardHandler)},
	)
	ended := make(chan error, 1)
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	go func() { ended <- server.Serve(ctx, claim.Listener) }()
	return claim, ended
}

func (f *folder) down(t *testing.T, port int, want string) {
	t.Helper()
	message, err := f.control("new").Down(t.Context(), port)
	if message != want || err != nil {
		t.Errorf("got %q, %v, want %q", message, err, want)
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, port := hold(t)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func hold(t *testing.T) (net.Listener, int) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return listener, listener.Addr().(*net.TCPAddr).Port
}

func foreign(t *testing.T) (port int) {
	t.Helper()
	other := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(other.Close)
	return other.Listener.Addr().(*net.TCPAddr).Port
}

func tooOld(t *testing.T, root string) (port int) {
	t.Helper()
	routes := http.NewServeMux()
	routes.HandleFunc("GET /__dev/identity", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprintf(w, `{"root":%q}`, root) })
	old := httptest.NewServer(routes)
	t.Cleanup(old.Close)
	return old.Listener.Addr().(*net.TCPAddr).Port
}

func assertEnds(t *testing.T, served <-chan error) {
	t.Helper()
	select {
	case err := <-served:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still serving")
	}
}

func assertServes(t *testing.T, served <-chan error) {
	t.Helper()
	select {
	case err := <-served:
		t.Errorf("stopped: %v", err)
	default:
	}
}

func assertNotices(t *testing.T, claim control.Claim, want string) {
	t.Helper()
	if got := strings.Join(claim.Notices, "\n"); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func assertFails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Errorf("got  %v\nwant %s", err, want)
	}
}

func assertNoState(t *testing.T, f *folder) {
	t.Helper()
	if _, err := os.Stat(f.state); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the state file is still there: %v", err)
	}
}

var editor = system{known: true, process: control.Process{PID: 42, Command: "node serve.js", Folder: "/elsewhere"}}

func TestASecondDevReportsTheFirst(t *testing.T) {
	here := newFolder(t, freePort(t))
	first, served := here.dev(t, "same", 0)
	second, _ := here.dev(t, "same", 0)
	if second.Listener != nil || second.Address != first.Address {
		t.Errorf("got %+v", second)
	}
	assertNotices(t, second, "this folder's preview is already running at "+first.Address+"; just down stops it")
	assertServes(t, served)
}

func TestDevReplacesAPreviewMadeFromOtherCode(t *testing.T) {
	here := newFolder(t, freePort(t))
	first, old := here.dev(t, "old", 0)
	second, served := here.dev(t, "new", 0)
	assertEnds(t, old)
	if second.Listener == nil || second.Address != first.Address {
		t.Errorf("got %+v after %+v", second, first)
	}
	assertNotices(t, second, "the code has changed since this folder's preview started, so a new one replaces it")
	assertServes(t, served)
	here.down(t, 0, "stopped this folder's preview at "+second.Address)
	assertEnds(t, served)
}

func TestDevGoesAroundATakenDefaultPort(t *testing.T) {
	t.Run("naming the program", func(t *testing.T) {
		here := newFolder(t, foreign(t))
		here.system = editor
		claim, served := here.dev(t, "new", 0)
		if claim.Port <= here.defaultPort {
			t.Errorf("got port %d", claim.Port)
		}
		assertNotices(t, claim, fmt.Sprintf("port %d is in use by pid 42 (node serve.js, in /elsewhere), so this preview takes port %d", here.defaultPort, claim.Port))
		assertServes(t, served)
	})
	t.Run("naming another folder's preview", func(t *testing.T) {
		there := newFolder(t, freePort(t))
		first, _ := there.dev(t, "new", 0)
		claim, _ := newFolder(t, first.Port).dev(t, "new", 0)
		assertNotices(t, claim, fmt.Sprintf("port %d is in use by the preview of %s (pid 7), so this preview takes port %d", first.Port, there.root, claim.Port))
	})
	t.Run("without a name to give", func(t *testing.T) {
		here := newFolder(t, foreign(t))
		claim, _ := here.dev(t, "new", 0)
		assertNotices(t, claim, fmt.Sprintf("port %d is in use by another program, so this preview takes port %d", here.defaultPort, claim.Port))
	})
}

func TestDevDoesNotLeaveAnExplicitPort(t *testing.T) {
	taken := foreign(t)
	here := newFolder(t, freePort(t))
	here.system = editor
	_, err := here.control("new").Claim(t.Context(), taken)
	assertFails(t, err, fmt.Sprintf("port %d is in use by pid 42 (node serve.js, in /elsewhere); without -port, just dev finds a free one", taken))
}

func TestDevMovesToAnExplicitPort(t *testing.T) {
	here := newFolder(t, freePort(t))
	_, old := here.dev(t, "same", 0)
	wanted := freePort(t)
	moved, served := here.dev(t, "same", wanted)
	assertEnds(t, old)
	assertNotices(t, moved, fmt.Sprintf("this folder's preview moves to port %d", wanted))
	here.down(t, 0, "stopped this folder's preview at "+moved.Address)
	assertEnds(t, served)
}

func TestDevStartsBesideAPreviewTooOldToStop(t *testing.T) {
	here := newFolder(t, 0)
	here.system = editor
	here.defaultPort = tooOld(t, here.root)
	claim, _ := here.dev(t, "new", 0)
	if claim.Listener == nil || claim.Port == here.defaultPort {
		t.Errorf("got %+v", claim)
	}
	assertNotices(t, claim, fmt.Sprintf("port %d is held by pid 42 (node serve.js, in /elsewhere), which this command cannot stop. To stop it: kill 42", here.defaultPort))
}

func TestDownFindsThePreviewOnAnyPort(t *testing.T) {
	here := newFolder(t, freePort(t))
	claim, served := here.dev(t, "new", freePort(t))
	here.down(t, 0, "stopped this folder's preview at "+claim.Address)
	assertEnds(t, served)
	assertNoState(t, here)
	here.down(t, 0, "no preview is running for this folder")
}

func TestALateCloseKeepsTheStateOfTheNextPreview(t *testing.T) {
	here := newFolder(t, freePort(t))
	port := freePort(t)
	first, old := here.dev(t, "old", port)
	second, _ := here.dev(t, "new", 0)
	assertEnds(t, old)
	_ = first.Listener.Close()
	if second.Port != port {
		t.Fatalf("got port %d", second.Port)
	}
	here.down(t, 0, "stopped this folder's preview at "+second.Address)
}

func TestDownForgetsAStaleState(t *testing.T) {
	here := newFolder(t, freePort(t))
	if err := os.MkdirAll(filepath.Dir(here.state), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Run("when nothing is there", func(t *testing.T) {
		if err := os.WriteFile(here.state, []byte(strconv.Itoa(freePort(t))), 0o644); err != nil {
			t.Fatal(err)
		}
		here.down(t, 0, "no preview is running for this folder")
		assertNoState(t, here)
	})
	t.Run("when something else is there", func(t *testing.T) {
		if err := os.WriteFile(here.state, []byte(strconv.Itoa(foreign(t))), 0o644); err != nil {
			t.Fatal(err)
		}
		here.down(t, 0, "no preview is running for this folder")
		assertNoState(t, here)
	})
	t.Run("when it is unreadable", func(t *testing.T) {
		if err := os.WriteFile(here.state, []byte("?"), 0o644); err != nil {
			t.Fatal(err)
		}
		here.down(t, 0, "no preview is running for this folder")
		assertNoState(t, here)
	})
}

func TestDownOnAPort(t *testing.T) {
	t.Run("stops another folder's preview and names it", func(t *testing.T) {
		there := newFolder(t, freePort(t))
		claim, served := there.dev(t, "new", 0)
		newFolder(t, freePort(t)).down(t, claim.Port, fmt.Sprintf("stopped the preview of %s on port %d", there.root, claim.Port))
		assertEnds(t, served)
	})
	t.Run("finds nothing", func(t *testing.T) {
		port := freePort(t)
		newFolder(t, freePort(t)).down(t, port, fmt.Sprintf("no preview is running on port %d", port))
	})
	t.Run("says how to stop a program it knows", func(t *testing.T) {
		here, port := newFolder(t, freePort(t)), foreign(t)
		here.system = editor
		_, err := here.control("new").Down(t.Context(), port)
		assertFails(t, err, fmt.Sprintf("port %d is held by pid 42 (node serve.js, in /elsewhere), which this command cannot stop. To stop it: kill 42", port))
	})
	t.Run("says so when it knows nothing", func(t *testing.T) {
		port := foreign(t)
		_, err := newFolder(t, freePort(t)).control("new").Down(t.Context(), port)
		assertFails(t, err, fmt.Sprintf("port %d is held by another program, which this command cannot stop. To stop it: quit that program", port))
	})
	t.Run("names the folder of a preview too old to stop", func(t *testing.T) {
		port := tooOld(t, "/old")
		_, err := newFolder(t, freePort(t)).control("new").Down(t.Context(), port)
		assertFails(t, err, fmt.Sprintf("port %d is held by the preview of /old, which this command cannot stop. To stop it: press Ctrl+C where it runs", port))
	})
	t.Run("does not wait forever for a silent program", func(t *testing.T) {
		silent, port := hold(t)
		defer silent.Close()
		_, err := newFolder(t, freePort(t)).control("new").Down(t.Context(), port)
		assertFails(t, err, fmt.Sprintf("port %d is held by another program, which this command cannot stop. To stop it: quit that program", port))
	})
}

func TestTwoFoldersStopOnlyTheirOwn(t *testing.T) {
	here := newFolder(t, freePort(t))
	there := newFolder(t, here.defaultPort)
	first, firstServed := here.dev(t, "new", 0)
	second, secondServed := there.dev(t, "new", 0)
	there.down(t, 0, "stopped this folder's preview at "+second.Address)
	assertEnds(t, secondServed)
	assertServes(t, firstServed)
	here.down(t, 0, "stopped this folder's preview at "+first.Address)
	assertEnds(t, firstServed)
}
