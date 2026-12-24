package typst_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/markdown"
)

func TestTagsBecomeEquationNumbers(t *testing.T) {
	t.Run("and leave the formula", func(t *testing.T) {
		compiler := &press{version: "0.15.1", page: article("<mi>a</mi>")}
		source := "a = b #tag(\"3.9\")\n"
		math, err := typesetter(compiler, &shelf{}).Typeset(t.Context(), []markdown.Formula{{Source: source, Display: true}})
		if err != nil {
			t.Fatal(err)
		}
		equation, err := math.Display(source)
		if err != nil || equation.Number != "3.9" || equation.LastRow {
			t.Errorf("got %+v, %v", equation, err)
		}
		if strings.Contains(compiler.documents[0], "3.9") {
			t.Error("typst was given the tag")
		}
	})
	t.Run("one for a block", func(t *testing.T) {
		_, err := typesetter(&press{}, &shelf{}).Typeset(t.Context(), []markdown.Formula{{Source: `a #tag("1") b #tag("2")`, Display: true, File: "post.md", Line: 3}})
		assertFails(t, err, "post.md:3: an equation block can carry one #tag")
	})
	t.Run("never inline", func(t *testing.T) {
		_, err := typesetter(&press{}, &shelf{}).Typeset(t.Context(), []markdown.Formula{inline(`a #tag("1")`, 3)})
		assertFails(t, err, "post.md:3: #tag only works in display maths")
	})
}
