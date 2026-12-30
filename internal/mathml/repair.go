package mathml

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var delimiterSizes = map[string]string{"-1": "1.2em", "-2": "1.8em", "-3": "2.4em", "-4": "3em"}

const (
	bar, hat, wideHat = "¯", "^", "\u0302"
	underline         = "\u0332"
	missingInTheFont  = "¨´"
)

var narrowAccents = map[string]string{
	"`": "`", "\u0300": "`", "´": "´", "\u0301": "´", hat: hat, "\u0302": hat, "~": "~", "\u0303": "~", "\u0360": "~",
	bar: bar, "\u0304": bar, "\u0305": bar, "‾": bar, "˘": "˘", "\u0306": "˘", "˙": "˙", "\u0307": "˙",
	"¨": "¨", "\u0308": "¨", "˚": "˚", "\u030A": "˚", "ˇ": "ˇ", "\u030C": "ˇ", "\u20D7": "\u20D7", "→": "\u20D7",
}

func (n *Node) isRow() bool {
	return n.Name == "math" || n.Name == "mrow" || n.Name == "mtd" || n.Name == "mstyle"
}

func (n *Node) repairRow() {
	if !n.isRow() {
		return
	}
	n.groupBraces()
	var children []*Node
	for _, child := range n.Children {
		last := len(children) - 1
		if child.isOperator("=") && last >= 0 && children[last].isOperator(":") {
			children[last].Text = ":="
			continue
		}
		children = append(children, child)
		if child.releaseFullStop() {
			children = append(children, &Node{Name: "mo", Text: ".", Attributes: map[string]string{}})
		}
	}
	n.Children = children
	for _, child := range n.Children {
		switch {
		case child.isOperator(":"):
			child.Attributes["lspace"], child.Attributes["rspace"] = "0.1667em", "0.2778em"
		case child.Name == "mi" && child.Text == ":":
			child.Name = "mo"
			child.Attributes["lspace"], child.Attributes["rspace"] = "0", "0.2778em"
		}
	}
}

// Treeblood hangs the index of a closing brace on the brace alone, and Chrome
// does not stretch the base of a script. The braces and what they hold become
// that base.
func (n *Node) groupBraces() {
	var children []*Node
	var open []int
	for _, child := range n.Children {
		switch {
		case child.isOperator("{"):
			open = append(open, len(children))
		case len(open) > 0 && child.isOperator("}"):
			open = open[:len(open)-1]
		case len(open) > 0 && child.isScriptOn("}"):
			start := open[len(open)-1]
			open = open[:len(open)-1]
			child.Children[0] = element("mrow", append(slices.Clone(children[start:]), child.Children[0])...)
			children = children[:start]
		}
		children = append(children, child)
	}
	n.Children = children
}

func (n *Node) isScriptOn(operator string) bool {
	return (n.Name == "msub" || n.Name == "msup" || n.Name == "msubsup") && n.Children[0].isOperator(operator)
}

func (n *Node) isOperator(text string) bool { return n.Name == "mo" && n.Text == text }

// Treeblood reads the full stop in x^2. as the decimal point of the exponent.
func (n *Node) releaseFullStop() bool {
	if n.Name != "msup" && n.Name != "msub" && n.Name != "msubsup" {
		return false
	}
	script := n.Children[len(n.Children)-1]
	number, stopped := strings.CutSuffix(script.Text, ".")
	if script.Name != "mn" || !stopped {
		return false
	}
	script.Text = number
	return true
}

// Treeblood enlarges the glyph for \bigg, which sits it on the baseline; a
// stretched operator is centred on the axis like the fractions beside it. It
// needs a row of its own, because Chrome does not stretch the base of a script.
func (n *Node) sizeDelimiter() {
	size, sized := delimiterSizes[n.Attributes["scriptlevel"]]
	if !sized || n.Name != "mi" && n.Name != "mo" {
		return
	}
	delete(n.Attributes, "scriptlevel")
	n.Name = "mo"
	n.Attributes["stretchy"] = "true"
	n.Attributes["symmetric"] = "true"
	n.Attributes["minsize"] = size
	n.Attributes["maxsize"] = size
	if n.Text == "|" {
		n.Attributes["lspace"], n.Attributes["rspace"] = "0.1em", "0.1em"
	}
	operator := *n
	*n = Node{Name: "mrow", Attributes: map[string]string{}, Children: []*Node{&operator}}
}

// Chrome sets a combining mark, which has no width, to the left of its letter,
// so the accent of one letter is the mark with a width of its own. Over several
// letters only the combining hat and arrow stretch, and no bar does: that one
// is drawn as a rule. Safari takes a mark the font lacks from another font
// only when the mark is not stretched.
func (n *Node) fitAccent() {
	if n.Name != "mover" && n.Name != "munder" || n.Attributes["accent"] != "true" || n.Children[1].Name != "mo" {
		return
	}
	base, mark := n.Children[0], n.Children[1]
	if mark.Text == underline {
		n.drawAsRule("m-under")
		return
	}
	narrow, known := narrowAccents[mark.Text]
	if !known {
		return
	}
	wide := utf8.RuneCountInString(base.plainText()) > 1
	switch {
	case wide && narrow == bar:
		n.drawAsRule("m-over")
	case wide && narrow == hat:
		mark.Text, mark.Attributes["stretchy"] = wideHat, "true"
	default:
		mark.Text, mark.Attributes["stretchy"] = narrow, strconv.FormatBool(!strings.Contains(missingInTheFont, narrow))
	}
}

func (n *Node) drawAsRule(class string) {
	*n = Node{Name: "mrow", Attributes: map[string]string{"class": class}, Children: n.Children[:1]}
}
