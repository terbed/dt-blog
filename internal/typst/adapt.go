package typst

import (
	"fmt"
	"slices"
	"strings"

	"terbe.dev/site/internal/mathml"
)

func adapt(node *mathml.Node) error {
	if style, styled := node.Attributes["style"]; styled {
		return fmt.Errorf("typst wants the inline style %q, which the site does not allow", style)
	}
	switch {
	case node.Name == "math" && node.Attributes["display"] == "":
		node.Attributes["display"] = "inline"
	case node.Name == "mtable":
		alignEquations(node)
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
