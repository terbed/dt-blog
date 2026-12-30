package typst_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/markdown"
)

func adapted(t *testing.T, body string) string {
	t.Helper()
	compiler := &press{version: "0.15.1", page: article(body)}
	math, err := typesetter(compiler, &shelf{}).Typeset(t.Context(), []markdown.Formula{inline("x", 1)})
	if err != nil {
		t.Fatal(err)
	}
	formula, err := math.Inline("x")
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(formula.Pieces, "")
}

func assertContains(t *testing.T, markup, want string) {
	t.Helper()
	if !strings.Contains(markup, want) {
		t.Errorf("no %s in\n%s", want, markup)
	}
}

func TestAlignedColumnsMeetAtTheRelation(t *testing.T) {
	markup := adapted(t, `<mtable class="multiline-equation aligned"><mtr><mtd><mi>a</mi></mtd><mtd><mi>b</mi></mtd></mtr></mtable>`)
	assertContains(t, markup, `<mtable displaystyle="true"><mtr><mtd class="m-right"><mi>a</mi></mtd><mtd class="m-left"><mi>b</mi>`)
}

func TestDelimitersStretchOnlyAroundTallContents(t *testing.T) {
	t.Run("not around a line", func(t *testing.T) {
		markup := adapted(t, `<mi>f</mi><mrow><mo>(</mo><mrow><mi>x</mi><mo>+</mo><mi>y</mi></mrow><mo>)</mo></mrow>`)
		assertContains(t, markup, `<mrow><mo stretchy="false">(</mo><mrow><mi>x</mi><mo>+</mo><mi>y</mi></mrow><mo stretchy="false">)</mo></mrow>`)
	})
	t.Run("but around a fraction", func(t *testing.T) {
		markup := adapted(t, `<mrow><mo>(</mo><mfrac><mi>x</mi><mi>y</mi></mfrac><mo>)</mo></mrow>`)
		assertContains(t, markup, `<mrow><mo>(</mo><mfrac>`)
	})
}

func TestLettersAreWrittenPlainAsLaTeXWritesThem(t *testing.T) {
	markup := adapted(t, `<msub><mi>𝑓</mi><mn>0</mn></msub><mi>𝛼</mi><mi>ℎ</mi><mi>𝜖</mi><mi>𝑋</mi><mi mathvariant="normal">𝑑</mi><mi>𝐰</mi>`)
	assertContains(t, markup, `<msub><mi>f</mi><mn>0</mn></msub><mi>α</mi><mi>h</mi><mi>ϵ</mi><mi>X</mi><mi mathvariant="normal">𝑑</mi><mi>𝐰</mi>`)
}

func TestTheHeightOfExponentsIsLeftToTheBrowser(t *testing.T) {
	markup := adapted(t, `<mover><mover accent="true"><mrow><mi style="math-shift: normal">x</mi></mrow><mo>⏞</mo></mover><mn>2</mn></mover>`)
	assertContains(t, markup, `<mrow><mi>x</mi></mrow><mo>⏞</mo>`)
}
