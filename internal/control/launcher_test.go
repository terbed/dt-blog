package control_test

import (
	"errors"
	"testing"
	"time"

	"terbe.dev/site/internal/control"
)

func launcher(here *folder, start func() error) *control.Launcher {
	return control.NewLauncher(
		&control.LauncherConfig{Timeout: 50 * time.Millisecond, Retry: 5 * time.Millisecond},
		&control.LauncherDeps{Find: here.control("new").Find, Start: start},
	)
}

func TestAnEditorFindsItsFoldersPreviewOnAnyPort(t *testing.T) {
	here := newFolder(t, foreign(t))
	claim, _ := here.dev(t, "old", 0)
	address, err := launcher(here, func() error { return errors.New("started another") }).Locate(t.Context())
	if address != claim.Address || err != nil {
		t.Errorf("got %q, %v", address, err)
	}
}

func TestAnEditorStartsAPreviewInsteadOfTakingAnothersFolder(t *testing.T) {
	there := newFolder(t, freePort(t))
	first, _ := there.dev(t, "new", 0)
	here := newFolder(t, first.Port)
	address, err := launcher(here, func() error { here.dev(t, "new", 0); return nil }).Locate(t.Context())
	if address == first.Address || address == "" || err != nil {
		t.Errorf("got %q, %v", address, err)
	}
}

func TestAPreviewThatNeverStartsIsReported(t *testing.T) {
	_, err := launcher(newFolder(t, freePort(t)), func() error { return nil }).Locate(t.Context())
	assertFails(t, err, "the preview did not start within 50ms; .preview/editor-preview.log says why")
}
