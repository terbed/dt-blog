package mathml

import "strings"

var delimiterSizes = map[string]string{"-1": "1.2em", "-2": "1.8em", "-3": "2.4em", "-4": "3em"}

func (n *Node) isRow() bool {
	return n.Name == "math" || n.Name == "mrow" || n.Name == "mtd" || n.Name == "mstyle"
}

func (n *Node) repairRow() {
	if !n.isRow() {
		return
	}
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
		if child.isOperator(":") {
			child.Attributes["lspace"], child.Attributes["rspace"] = "0.1667em", "0.2778em"
		}
	}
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
