package preview_test

import (
	"testing"
	"time"

	"terbe.dev/site/internal/preview"
)

func TestAJumpGoesToTheEditorUsedLast(t *testing.T) {
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: time.Hour, Most: 2})
	first, _, _ := editors.Connect("first")
	second, _, _ := editors.Connect("second")
	if err := editors.Used("first"); err != nil {
		t.Fatal(err)
	}
	if err := editors.Jump(preview.Location{File: "a.md", Line: 3}); err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || len(second) != 0 {
		t.Errorf("first has %d jumps, second %d", len(first), len(second))
	}
}

func TestOnlyTheNewestJumpWaits(t *testing.T) {
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: time.Hour, Most: 2})
	jumps, _, _ := editors.Connect("one")
	if err := editors.Jump(preview.Location{Line: 1}); err != nil {
		t.Fatal(err)
	}
	if err := editors.Jump(preview.Location{Line: 2}); err != nil {
		t.Fatal(err)
	}
	if got := <-jumps; got.Line != 2 {
		t.Errorf("got line %d", got.Line)
	}
}

func TestAJumpNeedsAnEditor(t *testing.T) {
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: time.Hour, Most: 2})
	_, disconnect, _ := editors.Connect("one")
	disconnect()
	if err := editors.Jump(preview.Location{}); err == nil {
		t.Error("jumped nowhere")
	}
}

func TestThePreviewIsUnattendedOnceTheLastEditorLeaves(t *testing.T) {
	editors := preview.NewEditors(&preview.EditorsConfig{Patience: 50 * time.Millisecond, Most: 2})
	_, disconnect, _ := editors.Connect("one")
	select {
	case <-editors.Unattended():
		t.Fatal("gave up while an editor was connected")
	case <-time.After(150 * time.Millisecond):
	}
	disconnect()
	select {
	case <-editors.Unattended():
	case <-time.After(5 * time.Second):
		t.Fatal("never gave up")
	}
}
