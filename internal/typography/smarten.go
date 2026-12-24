package typography

import (
	"html"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Parsers set quotes, dashes and ellipses in Markdown, after every other inline parser.
func Parsers() []util.PrioritizedValue {
	return []util.PrioritizedValue{
		util.Prioritized(&openingQuoteParser{}, 9998),
		util.Prioritized(extension.NewTypographerParser(), 9999),
	}
}

var plainParser = parser.NewParser(
	parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 1000)),
	parser.WithInlineParsers(Parsers()...),
)

// Smarten sets the same marks in text that is not Markdown, and folds its white space.
func Smarten(plain string) string {
	source := []byte(strings.Join(strings.Fields(plain), " "))
	var out strings.Builder
	_ = ast.Walk(plainParser.Parse(text.NewReader(source)), func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := node.(type) {
		case *ast.Text:
			out.Write(node.Segment.Value(source))
		case *ast.String:
			out.WriteString(html.UnescapeString(string(node.Value)))
		}
		return ast.WalkContinue, nil
	})
	return out.String()
}
