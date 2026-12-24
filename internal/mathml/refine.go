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
	n.repairRow()
	n.promoteNamedFunctions()
	n.attachPrimes()
	n.tightenSigns()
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

// Fonts draw the prime already raised, so it must not be set as a superscript.
func (n *Node) attachPrimes() {
	if n.Name == "msup" && n.Children[1].isPrime() {
		n.Name = "mrow"
	}
	for _, child := range n.Children {
		if child.isPrime() {
			child.Name = "mo"
			child.Attributes["form"] = "postfix"
			child.Attributes["lspace"] = "0"
			child.Attributes["rspace"] = "0"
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
		case ".":
			child.Attributes["lspace"] = "0"
			child.Attributes["rspace"] = "0"
		}
	}
}

func (n *Node) expectsOperand() bool {
	return n.Name == "mo" && !n.isPrime() && !strings.Contains(")]}|!.…", n.Text) && n.Attributes["form"] != "postfix"
}

func (n *Node) isPrime() bool {
	return n.plainText() == "′"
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
