package mathml

import "strings"

const (
	relations       = "=≈≠<>≤≥∈→⇒≡∼⟹"
	unbreakableSize = 8
)

// Browsers never break a line inside <math>. Like TeX, this offers a break after
// each relation outside parentheses, by ending one <math> and starting another.
func (n *Node) breakAtRelations() []*Node {
	row := n
	if len(n.Children) == 1 && n.Children[0].Name == "mrow" && len(n.Children[0].Attributes) == 0 {
		row = n.Children[0]
	}
	if len(row.Children) <= unbreakableSize {
		return []*Node{n}
	}
	var pieces []*Node
	depth, start := 0, 0
	for index, child := range row.Children {
		depth += child.nesting()
		if depth == 0 && index > 0 && index+1 < len(row.Children) && child.isRelation() {
			child.Attributes["form"] = "infix"
			pieces = append(pieces, n.withRow(row.Children[start:index+1]))
			start = index + 1
		}
	}
	return append(pieces, n.withRow(row.Children[start:]))
}

func (n *Node) withRow(children []*Node) *Node {
	return &Node{Name: n.Name, Attributes: n.Attributes, Children: []*Node{{Name: "mrow", Children: children}}}
}

func (n *Node) isRelation() bool {
	return n.Name == "mo" && n.Text != "" && (n.Text == ":=" || strings.Contains(relations, n.Text))
}

func (n *Node) nesting() int {
	if n.Name == "msup" || n.Name == "msub" || n.Name == "msubsup" {
		return n.Children[0].nesting()
	}
	switch {
	case n.Name != "mo":
		return 0
	case n.Text == "(" || n.Text == "[" || n.Text == "{":
		return 1
	case n.Text == ")" || n.Text == "]" || n.Text == "}":
		return -1
	default:
		return 0
	}
}
