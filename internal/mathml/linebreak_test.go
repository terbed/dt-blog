package mathml_test

import (
	"testing"
)

func TestLongInlineFormulasMayBreakAfterARelation(t *testing.T) {
	t.Run("outside parentheses", func(t *testing.T) {
		pieces := refined(t, `<mi>f</mi><mo>(</mo><mi>x</mi><mo>)</mo><mo>=</mo><mn>2</mn><mi>a</mi><mi>b</mi><mi>c</mi>`).Inline().Pieces
		if len(pieces) != 2 {
			t.Fatalf("got %q", pieces)
		}
		assertContains(t, pieces[0], `<mo form="infix">=</mo></mrow></math>`)
		assertContains(t, pieces[1], `<math><mrow><mn>2</mn>`)
	})
	t.Run("never inside them", func(t *testing.T) {
		pieces := refined(t, `<mi>a</mi><mi>b</mi><mi>c</mi><mo>(</mo><mi>x</mi><mo>=</mo><mn>1</mn><mo>)</mo><mi>e</mi>`).Inline().Pieces
		if len(pieces) != 1 {
			t.Errorf("got %q", pieces)
		}
	})
	t.Run("unless they are short", func(t *testing.T) {
		if pieces := refined(t, `<mi>x</mi><mo>=</mo><mn>1</mn>`).Inline().Pieces; len(pieces) != 1 {
			t.Errorf("got %q", pieces)
		}
	})
}
