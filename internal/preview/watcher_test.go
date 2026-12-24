package preview_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"terbe.dev/site/internal/preview"
)

func watch(t *testing.T, root string) <-chan []preview.Change {
	t.Helper()
	watcher := preview.NewWatcher(
		&preview.WatcherConfig{Folders: []string{"content"}, Interval: 5 * time.Millisecond},
		&preview.WatcherDeps{Files: os.DirFS(root), Log: slog.New(slog.DiscardHandler)},
	)
	changes := make(chan []preview.Change, 1)
	done := make(chan struct{})
	ctx, stop := context.WithCancel(context.Background())
	go func() {
		defer close(done)
		watcher.Run(ctx, func(_ context.Context, changed []preview.Change) { changes <- changed })
	}()
	t.Cleanup(func() { stop(); <-done })
	time.Sleep(50 * time.Millisecond)
	return changes
}

func write(t *testing.T, root, name, text string) {
	t.Helper()
	file := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func next(t *testing.T, changes <-chan []preview.Change) []preview.Change {
	t.Helper()
	select {
	case changed := <-changes:
		return changed
	case <-time.After(5 * time.Second):
		t.Fatal("no change was reported")
		return nil
	}
}

func TestTheWatcherNamesTheFileAndLineThatChanged(t *testing.T) {
	root := t.TempDir()
	write(t, root, "content/a.md", "one\ntwo\nthree\n")
	write(t, root, "content/b.md", "untouched\n")
	changes := watch(t, root)

	write(t, root, "content/a.md", "one\ntwo, edited\nthree\n")

	changed := next(t, changes)
	if len(changed) != 1 || changed[0] != (preview.Change{File: "content/a.md", Line: 2}) {
		t.Errorf("got %+v", changed)
	}
}

func TestTheWatcherReportsNewAndDeletedFiles(t *testing.T) {
	root := t.TempDir()
	write(t, root, "content/a.md", "one\n")
	changes := watch(t, root)

	write(t, root, "content/new.md", "hello\n")
	if changed := next(t, changes); len(changed) != 1 || changed[0].File != "content/new.md" {
		t.Errorf("got %+v", changed)
	}
	if err := os.Remove(filepath.Join(root, "content/new.md")); err != nil {
		t.Fatal(err)
	}
	if changed := next(t, changes); len(changed) != 0 {
		t.Errorf("got %+v", changed)
	}
}
