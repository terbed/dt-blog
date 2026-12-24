package preview

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

type Change struct {
	File string
	Line int
}

type WatcherConfig struct {
	Folders  []string
	Interval time.Duration
}

type WatcherDeps struct {
	Files fs.FS
	Log   *slog.Logger
}

type Watcher struct {
	folders  []string
	interval time.Duration
	files    fs.FS
	log      *slog.Logger
	texts    map[string]string
}

type stamp struct {
	size     int64
	modified time.Time
}

func NewWatcher(cfg *WatcherConfig, deps *WatcherDeps) *Watcher {
	return &Watcher{folders: cfg.Folders, interval: cfg.Interval, files: deps.Files, log: deps.Log, texts: map[string]string{}}
}

// Run reports a change once two polls in a row agree, because editors save in several steps.
func (w *Watcher) Run(ctx context.Context, changed func(context.Context, []Change)) {
	known := w.snapshot()
	for file := range known {
		w.compare(file)
	}
	pending := known
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		current := w.snapshot()
		settled := maps.Equal(current, pending)
		pending = current
		if !settled || maps.Equal(current, known) {
			continue
		}
		var changes []Change
		for _, file := range slices.Sorted(maps.Keys(current)) {
			if current[file] != known[file] {
				changes = append(changes, Change{File: file, Line: w.compare(file)})
			}
		}
		known = current
		changed(ctx, changes)
	}
}

func (w *Watcher) snapshot() map[string]stamp {
	stamps := map[string]stamp{}
	for _, folder := range w.folders {
		err := fs.WalkDir(w.files, folder, func(name string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || strings.HasPrefix(entry.Name(), ".") || strings.HasSuffix(entry.Name(), "~") {
				return ignoreVanished(err)
			}
			info, err := entry.Info()
			if err != nil {
				return ignoreVanished(err)
			}
			stamps[name] = stamp{size: info.Size(), modified: info.ModTime()}
			return nil
		})
		if err != nil {
			w.log.Warn("cannot watch", "folder", folder, "error", err)
		}
	}
	return stamps
}

func ignoreVanished(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (w *Watcher) compare(file string) (firstDifference int) {
	if path.Ext(file) != ".md" {
		return 1
	}
	data, err := fs.ReadFile(w.files, file)
	if err != nil {
		return 1
	}
	before, after := strings.Split(w.texts[file], "\n"), strings.Split(string(data), "\n")
	w.texts[file] = string(data)
	for index, line := range after {
		if index >= len(before) || before[index] != line {
			return index + 1
		}
	}
	return len(after)
}
