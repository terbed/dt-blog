package mathml_test

import (
	"strings"
	"testing"
)

func TestAFullStopAfterAnExponentIsPunctuation(t *testing.T) {
	assertContains(t, refined(t, `<msup><mi>ℝ</mi><mn>2.</mn></msup>`).String(), `<mn>2</mn></msup><mo lspace="0" rspace="0">.</mo>`)
	assertContains(t, refined(t, `<msup><mi>x</mi><mn>2.5</mn></msup>`).String(), `<mn>2.5</mn>`)
}

func TestADefinitionIsOneOperator(t *testing.T) {
	assertContains(t, refined(t, `<mi>I</mi><mo>:</mo><mo>=</mo><mn>2</mn>`).String(), `<mo>:=</mo>`)
	assertContains(t, refined(t, `<mi>f</mi><mo>:</mo><mi>A</mi>`).String(), `<mo lspace="0.1667em" rspace="0.2778em">:</mo>`)
}

func TestSizedDelimitersStretchAroundTheAxis(t *testing.T) {
	markup := refined(t, `<msubsup><mi scriptlevel="-3" stretchy="false">|</mi><mn>0</mn><mn>1</mn></msubsup>`).String()
	assertContains(t, markup, `minsize="2.4em"`)
	assertContains(t, markup, `symmetric="true"`)
	if strings.Contains(markup, "scriptlevel") {
		t.Errorf("got %s", markup)
	}
}

func TestBracesThatCarryAnIndexStretchTogether(t *testing.T) {
	got := refined(t, `<mo stretchy="true">{</mo><mfrac><mn>1</mn><mi>n</mi></mfrac><msub><mo stretchy="true">}</mo><mi>n</mi></msub><mo>+</mo><mn>1</mn>`).String()
	assertContains(t, got, `<msub><mrow><mo stretchy="true">{</mo><mfrac><mn>1</mn><mi>n</mi></mfrac><mo stretchy="true">}</mo></mrow><mi>n</mi></msub><mo>+</mo>`)
}
