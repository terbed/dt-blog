package markdown_test

import (
	"slices"
	"testing"

	"terbe.dev/site/internal/markdown"
)

func TestFormulasAreCollectedWithTheirLines(t *testing.T) {
	got := renderer(t, &markdown.RendererConfig{}).Formulas(source("A $x$ note[^n].\n\n> $$\n> y\n> $$\n\n[^n]: With $z$.\n"))
	want := []markdown.Formula{
		{Source: "x", File: "post.md", Line: 10},
		{Source: "y\n", Display: true, File: "post.md", Line: 13},
		{Source: "z", File: "post.md", Line: 16},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
