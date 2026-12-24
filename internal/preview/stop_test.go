package preview_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"terbe.dev/site/internal/preview"
)

func serveForReal(t *testing.T) (server *preview.Server, address string, served <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server = start(t).server
	ended := make(chan error, 1)
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	go func() { ended <- server.Serve(ctx, listener) }()
	return server, "http://" + listener.Addr().String(), ended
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

func TestThePreviewStopsWhenAsked(t *testing.T) {
	_, address, served := serveForReal(t)
	fixture := &fixture{address: address}
	if status := fixture.post(t, "/__dev/stop", "application/json", "{}"); status != 204 {
		t.Errorf("got %d", status)
	}
	assertEnds(t, served)
}

func TestAnotherSiteCannotStopThePreview(t *testing.T) {
	_, address, _ := serveForReal(t)
	fixture := &fixture{address: address}
	if status := fixture.postAs(t, "/__dev/stop", "Origin", "https://evil.example"); status != 403 {
		t.Errorf("got %d", status)
	}
	if status, _ := fixture.get(t, "/writing/a/"); status != 200 {
		t.Errorf("then got %d", status)
	}
}

func TestAnEditorDoesNotBringBackAStoppedPreview(t *testing.T) {
	server, address, served := serveForReal(t)
	located, sought := make(chan struct{}, 8), make(chan struct{}, 8)
	client := preview.NewClient(
		&preview.ClientConfig{ID: "helix", RetryAfter: time.Millisecond, Timeout: 5 * time.Second},
		&preview.ClientDeps{
			HTTP:   &http.Client{},
			Locate: func(context.Context) (string, error) { located <- struct{}{}; return address, nil },
			Find:   func(ctx context.Context) (string, error) { sought <- struct{}{}; <-ctx.Done(); return "", ctx.Err() },
		},
	)
	editor := &editor{connected: make(chan struct{}, 8), jumps: make(chan preview.Location, 8)}
	ctx, leave := context.WithCancel(t.Context())
	followed := make(chan error, 1)
	go func() { followed <- client.Follow(ctx, editor) }()
	defer func() { leave(); <-followed }()
	<-editor.connected

	server.Stop()

	assertEnds(t, served)
	select {
	case <-sought:
	case <-time.After(5 * time.Second):
		t.Fatal("the editor did not look for a preview")
	}
	if len(located) != 1 {
		t.Errorf("asked for a new preview %d times", len(located)-1)
	}
}
