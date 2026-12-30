package mathml_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/mathml"
)

func parse(t *testing.T, body string) *mathml.Node {
	t.Helper()
	root, err := mathml.Parse("<math><mrow>" + body + "</mrow></math>")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func refined(t *testing.T, body string) *mathml.Node {
	t.Helper()
	root := parse(t, body)
	if err := root.Refine(); err != nil {
		t.Fatal(err)
	}
	return root
}

func assertContains(t *testing.T, markup, want string) {
	t.Helper()
	if !strings.Contains(markup, want) {
		t.Errorf("no %s in\n%s", want, markup)
	}
}

func TestMarkupIsWrittenTheSameWayEveryTime(t *testing.T) {
	got := parse(t, `<mo stretchy="false" form="prefix">&lt;</mo><mo>&UnderBrace;</mo>`).String()
	if got != `<math><mrow><mo form="prefix" stretchy="false">&lt;</mo><mo>⏟</mo></mrow></math>` {
		t.Errorf("got %s", got)
	}
}

func TestOnlyOneFormulaIsRead(t *testing.T) {
	if _, err := mathml.Parse("<math></math><math></math>"); err == nil {
		t.Error("accepted two")
	}
	if _, err := mathml.Parse("<math><mi>x</math>"); err == nil {
		t.Error("accepted an open element")
	}
}

func TestTheBraceOverATermIsRead(t *testing.T) {
	got := parse(t, `<mover><mi>a</mi><mo>&OverBrace;</mo></mover>`).String()
	if got != `<math><mrow><mover><mi>a</mi><mo>⏞</mo></mover></mrow></math>` {
		t.Errorf("got %s", got)
	}
}
