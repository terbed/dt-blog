package latex_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/latex"
	"terbe.dev/site/internal/mathml"
)

func display(t *testing.T, source string) mathml.Equation {
	t.Helper()
	equation, err := latex.NewRenderer().Display(source)
	if err != nil {
		t.Fatal(err)
	}
	return equation
}

func inline(t *testing.T, source string) string {
	t.Helper()
	formula, err := latex.NewRenderer().Inline(source)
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

func TestEquationNumbers(t *testing.T) {
	t.Run("a tag leaves the formula and keeps its punctuation", func(t *testing.T) {
		equation := display(t, `a = b \tag{3.9}.`)
		if equation.Number != "3.9" || equation.LastRow {
			t.Errorf("got %+v", equation)
		}
		assertContains(t, equation.MathML, `rspace="0">.</mo>`)
	})
	t.Run("a tag inside align belongs to its last row", func(t *testing.T) {
		equation := display(t, "\\begin{align}\na &= b \\notag \\\\\n&= c \\tag{5.6}\n\\end{align}")
		if equation.Number != "5.6" || !equation.LastRow {
			t.Errorf("got %+v", equation)
		}
	})
	t.Run("a tag after align belongs to the whole block", func(t *testing.T) {
		if equation := display(t, "\\begin{align*}\na &= b\n\\end{align*}\\tag{1.3}"); equation.LastRow {
			t.Errorf("got %+v", equation)
		}
	})
	t.Run("two tags are refused", func(t *testing.T) {
		if _, err := latex.NewRenderer().Display(`a \tag{1} b \tag{2}`); err == nil {
			t.Error("accepted")
		}
	})
}

func TestAlignedColumnsMeetAtTheRelation(t *testing.T) {
	markup := display(t, `\begin{align*} a &= b \end{align*}`).MathML
	assertContains(t, markup, `<mtd class="m-right"><mi>a</mi></mtd><mtd class="m-left"><mo>=</mo>`)
}

func TestBothSpellingsOfAColourCoverTheBracedTerm(t *testing.T) {
	want := `<mi class="m-marked">x</mi><mo>+</mo><mi>y</mi>`
	assertContains(t, inline(t, `\textcolor{orange}{x} + y`), want)
	assertContains(t, inline(t, `\color{orange}{x} + y`), want)
}

func TestNumbersAreSetLikeProse(t *testing.T) {
	percentage, err := latex.NewRenderer().Inline(`14\%`)
	if err != nil || len(percentage.Pieces) != 0 || percentage.Text != "14%" {
		t.Errorf("got %+v, %v", percentage, err)
	}
	reference, err := latex.NewRenderer().Inline(`(1.3)`)
	if err != nil || len(reference.Pieces) != 0 || reference.Text != "(1.3)" {
		t.Errorf("got %+v, %v", reference, err)
	}
}

func TestUnsupportedCommandsAreErrors(t *testing.T) {
	_, err := latex.NewRenderer().Inline(`\nosuchthing{x}`)
	if err == nil || !strings.Contains(err.Error(), "nosuchthing") {
		t.Errorf("got %v", err)
	}
}

func TestOutputIsStable(t *testing.T) {
	source := `\begin{pmatrix} 1 & 2 \\ 3 & 4 \end{pmatrix}`
	if display(t, source) != display(t, source) {
		t.Error("two renderings differ")
	}
}

func TestADoubleBarIsNotASingleOne(t *testing.T) {
	assertContains(t, inline(t, `\|x\|`), `<mi>‖</mi><mi>x</mi><mi>‖</mi>`)
	assertContains(t, display(t, "\\begin{matrix} a \\\\| b | \\end{matrix}").MathML, `<mi>|</mi><mi>b</mi><mi>|</mi>`)
}

func assertRefused(t *testing.T, source, want string) {
	t.Helper()
	if _, err := latex.NewRenderer().Inline(source); err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
}

func TestUnbalancedMathsIsReportedOnOneLineWithoutMarkup(t *testing.T) {
	t.Run("a brace", func(t *testing.T) {
		assertRefused(t, `\frac{1`, `mismatched curly brace at position 1: frac{1`)
	})
	t.Run("an environment over several lines", func(t *testing.T) {
		assertRefused(t, "\\begin{matrix}\na &\n b", `mismatched environment (matrix) at position 0: matrix a & b`)
	})
}
