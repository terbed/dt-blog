package preview_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/preview"
)

type editor struct {
	connected chan struct{}
	jumps     chan preview.Location
}

func (e *editor) ShowCurrent(context.Context)          { e.connected <- struct{}{} }
func (e *editor) Jump(location preview.Location) error { e.jumps <- location; return nil }
func (e *editor) Warn(error) error                     { return nil }

func connect(t *testing.T, address string) (*preview.Client, *editor) {
	t.Helper()
	client := preview.NewClient(
		&preview.ClientConfig{ID: "helix", RetryAfter: 10 * time.Millisecond, Timeout: 5 * time.Second},
		&preview.ClientDeps{HTTP: &http.Client{}, Locate: func(context.Context) (string, error) { return address, nil }},
	)
	editor := &editor{connected: make(chan struct{}, 8), jumps: make(chan preview.Location, 8)}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- client.Follow(ctx, editor) }()
	t.Cleanup(func() { stop(); <-done })
	select {
	case <-editor.connected:
	case <-time.After(5 * time.Second):
		t.Fatal("never connected")
	}
	return client, editor
}

func TestTheClientCarriesBothDirections(t *testing.T) {
	fixture := start(t)
	client, editor := connect(t, fixture.address)

	if err := client.Show(t.Context(), preview.Location{File: "content/posts/a.md", Line: 2}); err != nil {
		t.Fatal(err)
	}
	if len(fixture.opened) != 1 {
		t.Errorf("opened %v", fixture.opened)
	}
	fixture.post(t, "/__dev/edit", "application/json", `{"path":"/writing/a/","line":5}`)
	if jump := <-editor.jumps; jump.Line != 5 {
		t.Errorf("got %+v", jump)
	}
}

func TestTheClientPassesOnWhyAPageCannotBeShown(t *testing.T) {
	client, _ := connect(t, start(t).address)
	err := client.Show(t.Context(), preview.Location{File: "README.md", Line: 1})
	if err == nil || !strings.Contains(err.Error(), "README.md has no page in the preview") {
		t.Errorf("got %v", err)
	}
}
