package mathml_test

import (
	"strings"
	"testing"
)

func TestColoursBecomeMonochromeEmphasis(t *testing.T) {
	t.Run("on the coloured term only", func(t *testing.T) {
		assertContains(t, refined(t, `<mi mathcolor="orange">x</mi><mo>+</mo><mi>y</mi>`).String(), `<mi class="m-marked">x</mi><mo>+</mo><mi>y</mi>`)
	})
	t.Run("an unknown colour is an error", func(t *testing.T) {
		if err := parse(t, `<mi mathcolor="mauve">x</mi>`).Refine(); err == nil {
			t.Error("accepted")
		}
	})
}

func TestUnsupportedCommandsAreErrors(t *testing.T) {
	err := parse(t, `<merror>nosuchthing</merror>`).Refine()
	if err == nil || !strings.Contains(err.Error(), "nosuchthing") {
		t.Errorf("got %v", err)
	}
}

func TestNamedFunctionsAreOperators(t *testing.T) {
	assertContains(t, refined(t, `<mn>2</mn><mi lspace="0.1em">sin</mi><mi>x</mi>`).String(), `<mo form="prefix" lspace="0.1667em" rspace="0.1667em">sin</mo>`)
	assertContains(t, refined(t, `<mi lspace="0.1em">log</mi><mo>(</mo><mi>x</mi><mo>)</mo>`).String(), `<mo form="prefix" lspace="0" rspace="0">log</mo>`)
}

func TestPrimesStayAttachedAtFullSize(t *testing.T) {
	want := `<mo form="postfix" lspace="0" rspace="0">′</mo>`
	assertContains(t, refined(t, `<mi>f</mi><mo>′</mo>`).String(), `<mi>f</mi>`+want)
	assertContains(t, refined(t, `<msup><mi>α</mi><mi>′</mi></msup>`).String(), `<mrow><mi>α</mi>`+want)
}

func TestSignsAfterARelationAreTight(t *testing.T) {
	assertContains(t, refined(t, `<mi>x</mi><mo>=</mo><mo>−</mo><mn>1</mn>`).String(), `<mo>=</mo><mo form="prefix">−</mo>`)
	assertContains(t, refined(t, `<mi>x</mi><mo>−</mo><mn>1</mn>`).String(), `<mi>x</mi><mo>−</mo>`)
	assertContains(t, refined(t, `<mo>)</mo><mo>−</mo><mn>1</mn>`).String(), `<mo>−</mo>`)
}
