package mathml_test

import (
	"testing"
)

func TestADisplayedNumberStaysAFormula(t *testing.T) {
	equation := refined(t, `<mn>5</mn>`).Equation("1.3", true)
	if equation.MathML != "<math><mrow><mn>5</mn></mrow></math>" || equation.Text != "5" || equation.Number != "1.3" || !equation.LastRow {
		t.Errorf("got %+v", equation)
	}
}
