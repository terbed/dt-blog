package mathml

type Equation struct {
	MathML  string
	Text    string
	Number  string
	LastRow bool
}

func (n *Node) Equation(number string, lastRow bool) Equation {
	return Equation{MathML: n.String(), Text: n.linear(), Number: number, LastRow: lastRow}
}
