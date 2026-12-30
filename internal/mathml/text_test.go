package mathml_test

import (
	"testing"
)

func assertText(t *testing.T, body, want string) {
	t.Helper()
	if got := refined(t, body).Inline().Text; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTextPutsAFormulaOnOneLine(t *testing.T) {
	t.Run("scripts", func(t *testing.T) {
		assertText(t, `<msub><mi>y</mi><mrow><mi>t</mi><mo>−</mo><mn>1</mn></mrow></msub>`, "y_(t−1)")
		assertText(t, `<msup><mi>x</mi><mn>2</mn></msup><mi>y</mi>`, "x^2 y")
		assertText(t, `<munderover><mo>∑</mo><mrow><mi>k</mi><mo>=</mo><mn>1</mn></mrow><mi>t</mi></munderover><mi>x</mi>`, "∑_(k=1)^t x")
	})
	t.Run("fractions and roots", func(t *testing.T) {
		assertText(t, `<mfrac><mi>a</mi><mrow><mi>b</mi><mo>+</mo><mn>1</mn></mrow></mfrac>`, "a/(b + 1)")
		assertText(t, `<msqrt><mn>2</mn><mi>π</mi></msqrt>`, "√2π")
	})
	t.Run("signs and operators", func(t *testing.T) {
		assertText(t, `<mi>x</mi><mo>=</mo><mo>−</mo><mn>1</mn>`, "x = −1")
		assertText(t, `<mn>2</mn><mi lspace="0.1em">sin</mi><mi>x</mi>`, "2 sin x")
	})
	t.Run("accents and braces", func(t *testing.T) {
		assertText(t, `<mover><mi>y</mi><mo>^</mo></mover>`, "y\u0302")
		assertText(t, `<munder><munder><mi>a</mi><mo>⏟</mo></munder><mi>n</mi></munder>`, "a_n")
		assertText(t, `<mover accent="true"><mrow><mi>x</mi><mi>y</mi></mrow><mo>^</mo></mover>`, "xy\u0302")
	})
	t.Run("primes", func(t *testing.T) {
		assertText(t, `<mi>f</mi><mo>′</mo><mo>(</mo><mi>x</mi><mo>)</mo>`, "f′(x)")
		assertText(t, `<mi>x</mi><msub><mo>'</mo><mi>n</mi></msub>`, "x′_n")
	})
	t.Run("rows", func(t *testing.T) {
		assertText(t, `<mtable><mtr><mtd><mi>a</mi></mtd><mtd><mo>=</mo><mi>b</mi></mtd></mtr><mtr><mtd><mi>c</mi></mtd></mtr></mtable>`, "a = b; c")
	})
}

func TestTextUsesTheLettersPeopleType(t *testing.T) {
	assertText(t, `<mi>𝐀</mi><mi>𝑦</mi><mi>ℎ</mi><mi>𝓏</mi>`, "Ayhz")
	assertText(t, `<mi>𝛼</mi><mi>𝜔</mi><mi>𝜕</mi><mi>𝛀</mi>`, "αω∂Ω")
	assertText(t, `<mi>x</mi><mn>𝟓</mn>`, "x5")
}
