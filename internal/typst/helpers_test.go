package typst_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/typst"
)

func typesetWithTypst(t *testing.T, source string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst is not installed")
	}
	math, err := typst.NewTypesetter(&typst.TypesetterConfig{Preview: true}, &typst.TypesetterDeps{
		Compiler: typst.NewCommand(&typst.CommandConfig{Binary: "typst", Timeout: 30 * time.Second}), Cache: &shelf{},
	}).Typeset(t.Context(), []markdown.Formula{inline(source, 1)})
	if err != nil {
		return "", err
	}
	formula, err := math.Inline(source)
	return strings.Join(formula.Pieces, ""), err
}

func TestMarksCarryTheirClass(t *testing.T) {
	markup, err := typesetWithTypst(t, "marked(a) solid(b) dashed(c) dotted(d) double(e) dim(f)")
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, markup, `<mrow class="m-marked"><mi>a</mi>`)
	assertContains(t, markup, `<mrow class="m-solid"><mi>b</mi>`)
	assertContains(t, markup, `<mrow class="m-dashed"><mi>c</mi>`)
	assertContains(t, markup, `<mrow class="m-dotted"><mi>d</mi>`)
	assertContains(t, markup, `<mrow class="m-double"><mi>e</mi>`)
	assertContains(t, markup, `<mrow class="m-dim"><mi>f</mi>`)
}

func TestRulesOverAndUnderATermAreDrawnByTheSite(t *testing.T) {
	markup, err := typesetWithTypst(t, "overline(x + y) underline(z)")
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, markup, `<mrow class="m-over"><mi>x</mi><mo>+</mo><mi>y</mi></mrow>`)
	assertContains(t, markup, `<mrow class="m-under"><mi>z</mi></mrow>`)
}

func TestColourIsRefusedAtItsFormula(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("typst is not installed")
	}
	command := typst.NewCommand(&typst.CommandConfig{Binary: "typst", Timeout: 30 * time.Second})
	_, err := typst.NewTypesetter(&typst.TypesetterConfig{Preview: true}, &typst.TypesetterDeps{Compiler: command, Cache: &shelf{}}).
		Typeset(t.Context(), []markdown.Formula{inline("x", 3), inline("#text(fill: red)[$x$]", 8)})
	assertFails(t, err, "post.md:8: typst: assertion failed: this site has no colour")
}
