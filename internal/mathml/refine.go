package mathml

import (
	"fmt"
	"strings"
)

var emphases = map[string]string{
	"orange": "m-marked",
	"yellow": "m-marked",
	"teal":   "m-solid",
	"blue":   "m-solid",
	"violet": "m-dashed",
	"purple": "m-dashed",
	"olive":  "m-dotted",
	"green":  "m-dotted",
	"red":    "m-double",
	"gray":   "m-dim",
}

const cellAlignment = "columnalign"

func (n *Node) Refine() error {
	if n.Name == "merror" {
		return fmt.Errorf(`unsupported command \%s`, n.plainText())
	}
	if colour, coloured := n.Attributes["mathcolor"]; coloured {
		emphasis, known := emphases[colour]
		if !known {
			return fmt.Errorf("the colour %q has no monochrome equivalent", colour)
		}
		delete(n.Attributes, "mathcolor")
		n.Attributes["class"] = emphasis
	}
	n.dropRedundantAttributes()
	n.unwrapSemantics()
	n.sizeDelimiter()
	n.fitAccent()
	if n.isRow() {
		n.groupBraces()
		n.repairRow()
		n.raisePrimes()
	}
	n.promoteNamedFunctions()
	n.markPrimes()
	n.tightenSigns()
	n.tightenScripts()
	for _, child := range n.Children {
		if err := child.Refine(); err != nil {
			return err
		}
	}
	return nil
}

func (n *Node) dropRedundantAttributes() {
	delete(n.Attributes, "style")
	delete(n.Attributes, "xmlns")
	if n.Name == "math" {
		delete(n.Attributes, "class")
	}
	if stretchy, misspelt := n.Attributes["strechy"]; misspelt {
		delete(n.Attributes, "strechy")
		n.Attributes["stretchy"] = stretchy
	}
	alignment, aligned := n.Attributes[cellAlignment]
	delete(n.Attributes, cellAlignment)
	delete(n.Attributes, "rowalign")
	if n.Name == "mtd" && aligned {
		n.Attributes["class"] = "m-" + alignment
	}
}

func (n *Node) unwrapSemantics() {
	if n.Name == "math" && len(n.Children) == 1 && n.Children[0].Name == "semantics" {
		n.Children = n.Children[0].Children[:1]
	}
}

// Treeblood writes \sin and \lim as identifiers, which MathML does not space as operators.
func (n *Node) promoteNamedFunctions() {
	for index, child := range n.Children {
		name := child
		if len(child.Children) > 0 && (child.Name == "munder" || child.Name == "msup" || child.Name == "msub") {
			name = child.Children[0]
		}
		if name.Name != "mi" || name.Attributes["lspace"] == "" {
			continue
		}
		name.Name = "mo"
		name.Attributes["form"] = "prefix"
		name.Attributes["lspace"] = "0"
		name.Attributes["rspace"] = "0.1667em"
		if index+1 < len(n.Children) && (n.Children[index+1].opensGroup() || n.Children[index+1].isPrime()) {
			name.Attributes["rspace"] = "0"
		}
		if index > 0 && n.Children[index-1].isOperand() {
			name.Attributes["lspace"] = "0.1667em"
		}
	}
}

// Maths fonts draw a prime large and low, and a smaller one raised for a
// superscript, so a prime is always set as one. Treeblood writes it beside its
// letter, and hangs on it the index or the power that follows.
func (n *Node) raisePrimes() {
	var children []*Node
	for _, child := range n.Children {
		if last := len(children) - 1; last >= 0 && children[last].takesPrime() {
			if primed := child.primed(children[last]); primed != nil {
				children[last] = primed
				continue
			}
		}
		children = append(children, child)
	}
	n.Children = children
}

func (n *Node) primed(base *Node) *Node {
	switch {
	case n.isPrime():
		return element("msup", base, n)
	case len(n.Children) == 0 || !n.Children[0].isPrime():
		return nil
	case n.Name == "msub":
		return element("msubsup", base, n.Children[1], n.Children[0])
	case n.Name == "msup":
		return element("msup", base, element("mrow", n.Children...))
	case n.Name == "msubsup":
		return element("msubsup", base, n.Children[1], element("mrow", n.Children[0], n.Children[2]))
	default:
		return nil
	}
}

func element(name string, children ...*Node) *Node {
	return &Node{Name: name, Attributes: map[string]string{}, Children: children}
}

func (n *Node) takesPrime() bool {
	return n.isOperand() || n.Name == "mo" && n.Text != "" && strings.Contains(")]}|", n.Text)
}

func (n *Node) markPrimes() {
	for _, child := range n.Children {
		if !child.isPrime() {
			continue
		}
		child.Name = "mo"
		child.Attributes["form"] = "postfix"
		child.Attributes["lspace"] = "0"
		child.Attributes["rspace"] = "0"
		if child.Text == "'" {
			child.Text = "′"
		}
	}
}

func (n *Node) tightenSigns() {
	for index, child := range n.Children {
		if child.Name != "mo" {
			continue
		}
		switch child.Text {
		case "−", "+", "±":
			if index > 0 && n.Children[index-1].expectsOperand() {
				child.Attributes["form"] = "prefix"
			}
		case ".", "/":
			child.Attributes["lspace"] = "0"
			child.Attributes["rspace"] = "0"
		}
	}
}

// As in TeX, the space around a sign or a relation closes up in an index, a
// power or a limit. What stands alone over or under a term is an accent, a
// brace or an arrow, and keeps its own.
func (n *Node) tightenScripts() {
	switch n.Name {
	case "munder", "mover":
		if n.Children[1].Name != "mo" {
			n.Children[1].closeUp()
		}
	case "msub", "msup", "msubsup", "munderover":
		for _, script := range n.Children[1:] {
			script.closeUp()
		}
	}
}

func (n *Node) closeUp() {
	if n.Name == "mo" && n.Attributes["lspace"] == "" && n.Attributes["rspace"] == "" && n.Attributes["largeop"] == "" {
		n.Attributes["lspace"], n.Attributes["rspace"] = "0", "0"
	}
	for _, child := range n.Children {
		child.closeUp()
	}
}

func (n *Node) expectsOperand() bool {
	return n.Name == "mo" && !n.isPrime() && !strings.Contains(")]}|!.…", n.Text) && n.Attributes["form"] != "postfix"
}

func (n *Node) isPrime() bool {
	text := n.plainText()
	return text == "'" || text != "" && strings.Contains("′″‴⁗", text)
}

func (n *Node) opensGroup() bool {
	return n.Name == "mo" && (n.Text == "(" || n.Text == "[") ||
		n.Name == "mrow" && len(n.Children) > 0 && n.Children[0].opensGroup()
}

func (n *Node) isOperand() bool {
	return n.Name != "mo" && n.Name != "mspace"
}

func (n *Node) plainText() string {
	text := n.Text
	for _, child := range n.Children {
		text += child.plainText()
	}
	return text
}
