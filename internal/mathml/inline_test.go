package mathml_test

import (
	"testing"
)

func assertProse(t *testing.T, body, want string) {
	t.Helper()
	if formula := refined(t, body).Inline(); len(formula.Pieces) != 0 || formula.Text != want {
		t.Errorf("got %+v, want the text %s", formula, want)
	}
}

func assertFormula(t *testing.T, body string) {
	t.Helper()
	if formula := refined(t, body).Inline(); len(formula.Pieces) == 0 {
		t.Errorf("%s was set as the text %s", body, formula.Text)
	}
}

func TestAPlainNumberIsProse(t *testing.T) {
	assertProse(t, `<mn>30</mn>`, "30")
	assertProse(t, `<mn>0.5</mn>`, "0.5")
	assertProse(t, `<mn>0.</mn>`, "0.")
	assertProse(t, `<mn>14</mn><mo>%</mo>`, "14%")
	assertProse(t, `<mo>−</mo><mn>1</mn>`, "−1")
	assertProse(t, `<mo>±</mo><mn>2.5</mn>`, "±2.5")
	assertProse(t, `<mn>1</mn><mo>,</mo><mn>000</mn>`, "1,000")
}

func TestAnEquationReferenceIsProse(t *testing.T) {
	assertProse(t, `<mo form="prefix">(</mo><mn>1.3</mn><mo form="postfix">)</mo>`, "(1.3)")
	assertProse(t, `<mrow><mo>(</mo><mn>12</mn><mo>)</mo></mrow>`, "(12)")
}

func TestAnythingMoreIsAFormula(t *testing.T) {
	assertFormula(t, `<mi>x</mi>`)
	assertFormula(t, `<mn>2</mn><mi>x</mi>`)
	assertFormula(t, `<mn>5</mn><mi>m</mi>`)
	assertFormula(t, `<mn>1</mn><mo>+</mo><mn>2</mn>`)
	assertFormula(t, `<mn>1</mn><mo>/</mo><mn>2</mn>`)
	assertFormula(t, `<mo>(</mo><mn>0</mn><mo>,</mo><mn>1</mn><mo>)</mo>`)
	assertFormula(t, `<mo>{</mo><mn>1</mn><mo>,</mo><mn>2</mn><mo>}</mo>`)
	assertFormula(t, `<msup><mn>2</mn><mn>3</mn></msup>`)
	assertFormula(t, `<mfrac><mn>1</mn><mn>2</mn></mfrac>`)
	assertFormula(t, `<msqrt><mn>2</mn></msqrt>`)
	assertFormula(t, `<mn mathcolor="orange">2</mn>`)
	assertFormula(t, `<mn>𝟓</mn>`)
}
