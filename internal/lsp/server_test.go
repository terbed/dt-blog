package lsp_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/lsp"
	"terbe.dev/site/internal/preview"
)

type window struct {
	shown []preview.Location
	err   error
}

func (w *window) Show(_ context.Context, location preview.Location) error {
	w.shown = append(w.shown, location)
	return w.err
}

func frame(body string) string { return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body) }

func serve(t *testing.T, window *window, messages ...string) (output string) {
	t.Helper()
	var out bytes.Buffer
	server := lsp.NewServer(&lsp.ServerConfig{Root: "/repo"}, &lsp.ServerDeps{
		Input: strings.NewReader(strings.Join(messages, "")), Output: &out, Preview: window,
	})
	if err := server.Serve(t.Context()); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func assertContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Errorf("no %s in\n%s", want, text)
	}
}

func TestOpeningAFileShowsItsPage(t *testing.T) {
	window := &window{}
	serve(t, window, frame(`{"method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///repo/content/posts/a%20b.md"}}}`))
	if len(window.shown) != 1 || window.shown[0] != (preview.Location{File: "content/posts/a b.md", Line: 1}) {
		t.Errorf("got %+v", window.shown)
	}
}

func TestFilesOutsideTheRepositoryAreIgnored(t *testing.T) {
	window := &window{}
	output := serve(t, window,
		frame(`{"method":"textDocument/didOpen","params":{"textDocument":{"uri":"file:///elsewhere/a.md"}}}`),
		frame(`{"id":1,"method":"textDocument/codeAction","params":{"textDocument":{"uri":"file:///elsewhere/a.md"}}}`))
	if len(window.shown) != 0 {
		t.Errorf("got %+v", window.shown)
	}
	assertContains(t, output, `"result":[]`)
}

func TestShowInBrowserFollowsTheCursor(t *testing.T) {
	output := serve(t, &window{}, frame(`{"id":7,"method":"textDocument/codeAction","params":{"textDocument":{"uri":"file:///repo/content/posts/a.md"},"range":{"start":{"line":41}}}}`))
	assertContains(t, output, `"title":"Show in browser"`)
	assertContains(t, output, `"arguments":[{"file":"content/posts/a.md","line":42}]`)
	assertContains(t, output, `"id":7`)
}

func TestTheCommandReportsFailureToTheEditor(t *testing.T) {
	window := &window{err: errors.New("README.md has no page")}
	output := serve(t, window, frame(`{"id":8,"method":"workspace/executeCommand","params":{"command":"site.showInBrowser","arguments":[{"file":"README.md","line":3}]}}`))
	if len(window.shown) != 1 || window.shown[0].Line != 3 {
		t.Errorf("got %+v", window.shown)
	}
	assertContains(t, output, `"method":"window/showMessage"`)
	assertContains(t, output, "README.md has no page")
}

func TestUnknownRequestsAreRefusedAndNotificationsIgnored(t *testing.T) {
	output := serve(t, &window{}, frame(`{"id":2,"method":"textDocument/hover","params":{}}`), frame(`{"method":"$/progress","params":{}}`))
	assertContains(t, output, `"code":-32601`)
	if strings.Count(output, "Content-Length") != 1 {
		t.Errorf("got %s", output)
	}
}

func TestTheServerStopsWhileItWaitsForTheEditor(t *testing.T) {
	silent, editor := io.Pipe()
	defer editor.Close()
	server := lsp.NewServer(&lsp.ServerConfig{Root: "/repo"}, &lsp.ServerDeps{Input: silent, Output: io.Discard, Preview: &window{}})
	ctx, stop := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- server.Serve(ctx) }()
	stop()
	select {
	case err := <-served:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting")
	}
}

func TestAJumpPutsTheCursorOnTheLine(t *testing.T) {
	var out bytes.Buffer
	server := lsp.NewServer(&lsp.ServerConfig{Root: "/repo"}, &lsp.ServerDeps{Input: strings.NewReader(""), Output: &out, Preview: &window{}})
	if err := server.Jump(preview.Location{File: "content/posts/a.md", Line: 5}); err != nil {
		t.Fatal(err)
	}
	assertContains(t, out.String(), `"uri":"file:///repo/content/posts/a.md"`)
	assertContains(t, out.String(), `"start":{"character":0,"line":4}`)
}
