package typst

import (
	"fmt"
	"slices"
	"strings"

	"terbe.dev/site/internal/mathml"
)

// Under a brace Typst states how high exponents sit, in the one inline style it
// writes. The browser's own choice there differs by a hair.
const heightOfExponents = "math-shift:"

func adapt(node *mathml.Node) error {
	if style, styled := node.Attributes["style"]; styled {
		if !strings.HasPrefix(style, heightOfExponents) {
			return fmt.Errorf("typst wants the inline style %q, which the site does not allow", style)
		}
		delete(node.Attributes, "style")
	}
	switch {
	case node.Name == "math" && node.Attributes["display"] == "":
		node.Attributes["display"] = "inline"
	case node.Name == "mtable":
		alignEquations(node)
	case node.Name == "mi" && node.Attributes["mathvariant"] == "":
		node.Text = plainLetter(node.Text)
	case isDelimited(node) && !isTall(node):
		keepDelimitersLow(node)
	}
	for _, child := range node.Children {
		if err := adapt(child); err != nil {
			return err
		}
	}
	return nil
}

var italicRanges = []struct{ first, last, plain rune }{
	{'𝐴', '𝑍', 'A'}, {'𝑎', '𝑧', 'a'}, {'𝛢', '𝛲', 'Α'}, {'𝛴', '𝛺', 'Σ'}, {'𝛼', '𝜔', 'α'},
}

var italicStrays = map[rune]rune{
	'ℎ': 'h', '𝛳': 'ϴ', '𝛻': '∇', '𝜕': '∂', '𝜖': 'ϵ', '𝜗': 'ϑ', '𝜘': 'ϰ', '𝜙': 'ϕ', '𝜚': 'ϱ', '𝜛': 'ϖ',
}

// Typst writes 𝑓 where LaTeX writes f and leaves the italic to the browser.
// Chrome measures 𝑓 with its tail and sets a subscript lower after it.
func plainLetter(text string) string {
	letters := []rune(text)
	if len(letters) != 1 {
		return text
	}
	if plain, stray := italicStrays[letters[0]]; stray {
		return string(plain)
	}
	for _, italics := range italicRanges {
		if letters[0] >= italics.first && letters[0] <= italics.last {
			return string(italics.plain + letters[0] - italics.first)
		}
	}
	return text
}

func alignEquations(table *mathml.Node) {
	classes := strings.Fields(table.Attributes["class"])
	delete(table.Attributes, "class")
	if slices.Contains(classes, "multiline-equation") {
		table.Attributes["displaystyle"] = "true"
	}
	if !slices.Contains(classes, "aligned") {
		return
	}
	for _, row := range table.Children {
		for column, cell := range row.Children {
			cell.Attributes["class"] = []string{"m-right", "m-left"}[column%2]
		}
	}
}

// Typst lets every delimiter stretch, and Chrome then picks a larger glyph even
// around a single line. As in LaTeX, only what is taller than a line needs that.
func keepDelimitersLow(group *mathml.Node) {
	group.Children[0].Attributes["stretchy"] = "false"
	group.Children[len(group.Children)-1].Attributes["stretchy"] = "false"
}

func isDelimited(node *mathml.Node) bool {
	last := len(node.Children) - 1
	return node.Name == "mrow" && last > 0 && isOneOf(node.Children[0], "([{|‖") && isOneOf(node.Children[last], ")]}|‖")
}

func isOneOf(node *mathml.Node, delimiters string) bool {
	return node.Name == "mo" && node.Text != "" && strings.Contains(delimiters, node.Text)
}

func isTall(node *mathml.Node) bool {
	return slices.Contains([]string{"mfrac", "mtable", "msqrt", "mroot", "munder", "munderover"}, node.Name) ||
		slices.ContainsFunc(node.Children, isTall)
}
