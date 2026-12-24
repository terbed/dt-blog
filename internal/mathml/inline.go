package mathml

import "regexp"

// Inline is a formula in a sentence. A line may break between its pieces. A
// plain number or equation reference has none: its text is set like the prose.
type Inline struct {
	Pieces []string
	Text   string
}

var plainNumber = regexp.MustCompile(`^(?:[−+±]?(?:\d{1,3}(?:,\d{3})+|\d+)(?:\.\d+)?%?\.?|\(\d+(?:\.\d+)*\))$`)

func (n *Node) Inline() Inline {
	if text := n.plainText(); n.isUnstyledRow() && plainNumber.MatchString(text) {
		return Inline{Text: text}
	}
	formula := Inline{Text: n.linear()}
	for _, piece := range n.breakAtRelations() {
		formula.Pieces = append(formula.Pieces, piece.String())
	}
	return formula
}

func (n *Node) isUnstyledRow() bool {
	switch n.Name {
	case "math", "mrow", "mn", "mo":
	default:
		return false
	}
	if n.Attributes["class"] != "" {
		return false
	}
	for _, child := range n.Children {
		if !child.isUnstyledRow() {
			return false
		}
	}
	return true
}
