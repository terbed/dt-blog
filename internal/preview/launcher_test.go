package preview_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"terbe.dev/site/internal/preview"
)

func launcher(address, root string, start func() error) *preview.Launcher {
	return preview.NewLauncher(
		&preview.LauncherConfig{Address: address, Root: root, Timeout: 50 * time.Millisecond, Retry: 5 * time.Millisecond},
		&preview.LauncherDeps{HTTP: &http.Client{}, Start: start},
	)
}

func TestTheLauncher(t *testing.T) {
	started := 0
	launch := func() error { started++; return nil }

	t.Run("reuses the preview of this checkout", func(t *testing.T) {
		started = 0
		address, err := launcher(start(t).address, "/repo", launch).Locate(context.Background())
		if err != nil || address == "" || started != 0 {
			t.Errorf("got %q, %v after %d starts", address, err, started)
		}
	})
	t.Run("leaves another checkout alone", func(t *testing.T) {
		started = 0
		if _, err := launcher(start(t).address, "/other", launch).Locate(context.Background()); err == nil || started != 0 {
			t.Errorf("got %v after %d starts", err, started)
		}
	})
	t.Run("starts one and gives up when it never answers", func(t *testing.T) {
		started = 0
		if _, err := launcher("http://127.0.0.1:1", "/repo", launch).Locate(context.Background()); err == nil || started != 1 {
			t.Errorf("got %v after %d starts", err, started)
		}
	})
}
