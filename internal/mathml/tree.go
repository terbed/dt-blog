package mathml

import (
	"encoding/xml"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
)

type Node struct {
	Name       string
	Attributes map[string]string
	Children   []*Node
	Text       string
}

var braceEntities = strings.NewReplacer("&UnderBrace;", "⏟", "&OverBrace;", "⏞")

func Parse(markup string) (*Node, error) {
	decoder := xml.NewDecoder(strings.NewReader(braceEntities.Replace(markup)))
	decoder.Entity = xml.HTMLEntity
	document := &Node{}
	open := []*Node{document}
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		parent := open[len(open)-1]
		switch token := token.(type) {
		case xml.StartElement:
			child := &Node{Name: token.Name.Local, Attributes: map[string]string{}}
			for _, attribute := range token.Attr {
				child.Attributes[attribute.Name.Local] = attribute.Value
			}
			parent.Children = append(parent.Children, child)
			open = append(open, child)
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			parent.Text += string(token)
		}
	}
	if len(document.Children) != 1 {
		return nil, errors.New("expected one <math> element")
	}
	return document.Children[0], nil
}

func (n *Node) String() string {
	var out strings.Builder
	n.write(&out)
	return out.String()
}

func (n *Node) write(out *strings.Builder) {
	out.WriteString("<" + n.Name)
	for _, name := range slices.Sorted(maps.Keys(n.Attributes)) {
		out.WriteString(" " + name + `="` + escape(n.Attributes[name]) + `"`)
	}
	out.WriteString(">")
	for _, child := range n.Children {
		child.write(out)
	}
	if len(n.Children) == 0 {
		out.WriteString(escape(n.Text))
	}
	out.WriteString("</" + n.Name + ">")
}

func escape(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(text)
}
