package output_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"terbe.dev/site/internal/output"
)

func assertFile(t *testing.T, file, want string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("%s holds %q", file, data)
	}
}

func TestReplaceLeavesNothingFromTheLastBuild(t *testing.T) {
	root := filepath.Join(t.TempDir(), "dist")
	directory := output.NewDirectory(&output.DirectoryConfig{Path: root})
	if err := directory.Replace(t.Context(), map[string][]byte{"/old/index.html": []byte("old")}); err != nil {
		t.Fatal(err)
	}
	if err := directory.Replace(t.Context(), map[string][]byte{"/index.html": []byte("new")}); err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(root, "index.html"), "new")
	if _, err := os.Stat(filepath.Join(root, "old")); !os.IsNotExist(err) {
		t.Error("the old page is still there")
	}
}

func TestAnInterruptedReplaceKeepsTheLastBuild(t *testing.T) {
	folder := t.TempDir()
	root := filepath.Join(folder, "dist")
	directory := output.NewDirectory(&output.DirectoryConfig{Path: root})
	if err := directory.Replace(t.Context(), map[string][]byte{"/index.html": []byte("old")}); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := directory.Replace(ctx, map[string][]byte{"/index.html": []byte("new")}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	assertFile(t, filepath.Join(root, "index.html"), "old")
	if entries, err := os.ReadDir(folder); err != nil || len(entries) != 1 {
		t.Errorf("left %v, %v", entries, err)
	}
}

func TestReplaceCannotWriteOutsideItsFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "dist")
	directory := output.NewDirectory(&output.DirectoryConfig{Path: root})
	if err := directory.Replace(t.Context(), map[string][]byte{"/../escape.txt": []byte("x")}); err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(root, "escape.txt"), "x")
}

func TestCreateNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	directory := output.NewDirectory(&output.DirectoryConfig{Path: root})
	if err := directory.Create("posts/a.md", []byte("first")); err != nil {
		t.Fatal(err)
	}
	if err := directory.Create("posts/a.md", []byte("second")); err == nil {
		t.Error("overwrote the first file")
	}
	assertFile(t, filepath.Join(root, "posts", "a.md"), "first")
}
