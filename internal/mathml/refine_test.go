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

func TestPrimesAreSuperscripts(t *testing.T) {
	prime := func(text string) string { return `<mo form="postfix" lspace="0" rspace="0">` + text + `</mo>` }
	t.Run("beside a letter", func(t *testing.T) {
		assertContains(t, refined(t, `<mi>f</mi><mo>′</mo><mo>(</mo>`).String(), `<msup><mi>f</mi>`+prime("′")+`</msup><mo>(</mo>`)
		assertContains(t, refined(t, `<mi>f</mi><mo>″</mo>`).String(), `<msup><mi>f</mi>`+prime("″")+`</msup>`)
	})
	t.Run("beside a closing bracket", func(t *testing.T) {
		assertContains(t, refined(t, `<mo>(</mo><mi>u</mi><mo>)</mo><mo>′</mo>`).String(), `<mi>u</mi><msup><mo>)</mo>`+prime("′")+`</msup>`)
	})
	t.Run("with the index or the power that treeblood hangs on it", func(t *testing.T) {
		assertContains(t, refined(t, `<mi>x</mi><msub><mo>'</mo><mi>n</mi></msub>`).String(), `<msubsup><mi>x</mi><mi>n</mi>`+prime("′")+`</msubsup>`)
		assertContains(t, refined(t, `<mi>y</mi><msup><mo>'</mo><mn>2</mn></msup>`).String(), `<msup><mi>y</mi><mrow>`+prime("′")+`<mn>2</mn></mrow></msup>`)
	})
	t.Run("already raised", func(t *testing.T) {
		assertContains(t, refined(t, `<msup><mi>α</mi><mi>′</mi></msup>`).String(), `<msup><mi>α</mi>`+prime("′")+`</msup>`)
	})
}

func TestSignsAfterARelationAreTight(t *testing.T) {
	assertContains(t, refined(t, `<mi>x</mi><mo>=</mo><mo>−</mo><mn>1</mn>`).String(), `<mo>=</mo><mo form="prefix">−</mo>`)
	assertContains(t, refined(t, `<mi>x</mi><mo>−</mo><mn>1</mn>`).String(), `<mi>x</mi><mo>−</mo>`)
	assertContains(t, refined(t, `<mo>)</mo><mo>−</mo><mn>1</mn>`).String(), `<mo>−</mo>`)
}

func TestAnAccentFitsWhatItStandsOver(t *testing.T) {
	over := func(base, mark string) string {
		return refined(t, `<mover accent="true">`+base+`<mo stretchy="true">`+mark+`</mo></mover>`).String()
	}
	t.Run("one letter takes a mark with a width of its own", func(t *testing.T) {
		assertContains(t, refined(t, "<mover accent=\"true\"><mi>x</mi><mo>\u0304</mo></mover>").String(), `<mover accent="true"><mi>x</mi><mo stretchy="true">¯</mo></mover>`)
		assertContains(t, over(`<mi>z</mi>`, "‾"), `<mo stretchy="true">¯</mo>`)
		assertContains(t, over(`<mi>v</mi>`, "\u20D7"), "<mo stretchy=\"true\">\u20D7</mo>")
	})
	t.Run("a mark the font lacks is not stretched, or Safari draws none", func(t *testing.T) {
		assertContains(t, over(`<mi>x</mi>`, "\u0308"), `<mo stretchy="false">¨</mo>`)
	})
	t.Run("a hat and an arrow stretch over several", func(t *testing.T) {
		assertContains(t, over(`<mrow><mi>x</mi><mi>y</mi></mrow>`, "^"), "<mo stretchy=\"true\">\u0302</mo>")
		assertContains(t, over(`<mrow><mi>A</mi><mi>B</mi></mrow>`, "→"), "<mo stretchy=\"true\">\u20D7</mo>")
	})
	t.Run("a bar over or under several is a rule", func(t *testing.T) {
		assertContains(t, over(`<mrow><mi>x</mi><mo>+</mo><mi>y</mi></mrow>`, "‾"), `<mrow class="m-over"><mrow><mi>x</mi><mo>+</mo><mi>y</mi></mrow></mrow>`)
		assertContains(t, refined(t, "<munder accent=\"true\"><mi>x</mi><mo stretchy=\"true\">\u0332</mo></munder>").String(), `<mrow class="m-under"><mi>x</mi></mrow>`)
	})
}

func TestSpacesCloseUpInAnIndexAPowerAndALimit(t *testing.T) {
	tight := `<mo lspace="0" rspace="0">`
	assertContains(t, refined(t, `<msub><mi>a</mi><mrow><mi>i</mi><mo>+</mo><mn>1</mn></mrow></msub>`).String(), tight+`+</mo>`)
	assertContains(t, refined(t, `<munderover><mo largeop="true">∑</mo><mrow><mi>k</mi><mo>=</mo><mn>0</mn></mrow><mi>n</mi></munderover>`).String(), `<mo largeop="true">∑</mo><mrow><mi>k</mi>`+tight+`=</mo>`)
	assertContains(t, refined(t, `<msup><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow><mn>2</mn></msup>`).String(), `<mi>a</mi><mo>+</mo><mi>b</mi>`)
}

func TestASlashAndAColonAreSetAsInTeX(t *testing.T) {
	assertContains(t, refined(t, `<mi>e</mi><mo>/</mo><mn>2</mn>`).String(), `<mi>e</mi><mo lspace="0" rspace="0">/</mo><mn>2</mn>`)
	assertContains(t, refined(t, `<mi>f</mi><mi>:</mi><mi>X</mi>`).String(), `<mi>f</mi><mo lspace="0" rspace="0.2778em">:</mo><mi>X</mi>`)
}
