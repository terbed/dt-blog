package markdown

import (
	"bytes"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"terbe.dev/site/internal/mathml"
)

var (
	kindFormula  = ast.NewNodeKind("Formula")
	kindEquation = ast.NewNodeKind("Equation")
	fence        = []byte("$$")
)

type formula struct {
	ast.BaseInline
	source   string
	position int
	set      mathml.Inline
}

func (n *formula) Kind() ast.NodeKind            { return kindFormula }
func (n *formula) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type formulaParser struct{}

func (p *formulaParser) Trigger() []byte { return []byte{'$'} }

// A dollar opens maths before a non-space and closes it after one, unless a
// digit follows, so that prices such as $5 and $10 stay prose.
func (p *formulaParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, segment := block.PeekLine()
	if len(line) < 3 || line[1] == '$' || util.IsSpace(line[1]) {
		return nil
	}
	for index := 2; index < len(line); index++ {
		if line[index] != '$' || line[index-1] == '\\' {
			continue
		}
		if util.IsSpace(line[index-1]) || index+1 < len(line) && util.IsNumeric(line[index+1]) {
			return nil
		}
		block.Advance(index + 1)
		return &formula{source: string(line[1:index]), position: segment.Start}
	}
	return nil
}

type equation struct {
	ast.BaseBlock
	closed bool
	inline []byte
	set    mathml.Equation
}

func (n *equation) Kind() ast.NodeKind            { return kindEquation }
func (n *equation) IsRaw() bool                   { return true }
func (n *equation) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

func (n *equation) source(body []byte) string {
	if n.inline != nil {
		return string(n.inline)
	}
	return string(n.Lines().Value(body))
}

type equationParser struct{}

func (p *equationParser) Trigger() []byte { return []byte{'$'} }

func (p *equationParser) Open(_ ast.Node, reader text.Reader, _ parser.Context) (ast.Node, parser.State) {
	line, segment := reader.PeekLine()
	content, opened := bytes.CutPrefix(bytes.TrimSpace(line), fence)
	if !opened {
		return nil, parser.NoChildren
	}
	node := &equation{}
	if len(content) == 0 {
		reader.Advance(segment.Len() - 1)
		return node, parser.NoChildren
	}
	single, closed := bytes.CutSuffix(content, fence)
	if !closed {
		return nil, parser.NoChildren
	}
	node.closed, node.inline = true, single
	node.Lines().Append(segment)
	reader.Advance(segment.Len() - 1)
	return node, parser.NoChildren
}

func (p *equationParser) Continue(node ast.Node, reader text.Reader, _ parser.Context) parser.State {
	equation := node.(*equation)
	if equation.closed {
		return parser.Close
	}
	line, segment := reader.PeekLine()
	if bytes.Equal(bytes.TrimSpace(line), fence) {
		equation.closed = true
		reader.Advance(segment.Len() - 1)
		return parser.Close
	}
	node.Lines().Append(segment)
	reader.Advance(segment.Len() - 1)
	return parser.Continue | parser.NoChildren
}

func (p *equationParser) Close(ast.Node, text.Reader, parser.Context) {}
func (p *equationParser) CanInterruptParagraph() bool                 { return true }
func (p *equationParser) CanAcceptIndentedLine() bool                 { return false }

func (r *resolver) typesetMath(root ast.Node) error {
	return ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		position := 0
		var err error
		switch node := node.(type) {
		case *formula:
			position = node.position
			node.set, err = r.math.Inline(node.source)
		case *equation:
			position = r.position(node)
			if !node.closed {
				return ast.WalkStop, r.failuref(position, "the $$ block never closes")
			}
			node.set, err = r.math.Display(node.source(r.body))
		}
		if err != nil {
			return ast.WalkStop, r.failure(position, err)
		}
		return ast.WalkContinue, nil
	})
}

func (r *resolver) formula(node *formula) {
	pieces := node.set.Pieces
	if len(pieces) == 0 {
		replace(node, &inlineFragment{html: html.EscapeString(node.set.Text)})
		return
	}
	r.document.HasMath = true
	last := len(pieces) - 1
	opening, closing := r.takeOpening(node.PreviousSibling()), r.takeClosing(node.NextSibling())
	pieces[0] = opening + pieces[0]
	pieces[last] += closing
	if opening != "" || last == 0 && closing != "" {
		pieces[0] = unbroken(pieces[0])
	}
	if last > 0 && closing != "" {
		pieces[last] = unbroken(pieces[last])
	}
	if utf8.RuneCountInString(node.set.Text) > longestBeforeNote {
		replace(node, &inlineFragment{html: strings.Join(pieces, "<wbr>")})
		return
	}
	tail := pieces[last]
	pieces[last] = ""
	replace(node, &inlineFragment{html: strings.Join(pieces, "<wbr>"), tail: tail})
}

// A formula up to this many characters shares a phone's line with a note marker.
const longestBeforeNote = 20

func unbroken(markup string) string { return `<span class="unbroken">` + markup + `</span>` }

// A line may break on either side of any <math>, which would strand the punctuation that touches it.
func (r *resolver) takeClosing(next ast.Node) string {
	text, isText := next.(*ast.Text)
	if !isText || text.Segment.Len() == 0 || !bytes.ContainsRune([]byte(".,;:!?)"), rune(r.body[text.Segment.Start])) {
		return ""
	}
	mark := string(r.body[text.Segment.Start])
	text.Segment = text.Segment.WithStart(text.Segment.Start + 1)
	return mark
}

func (r *resolver) takeOpening(previous ast.Node) string {
	text, isText := previous.(*ast.Text)
	if !isText || text.SoftLineBreak() || text.HardLineBreak() || !bytes.HasSuffix(text.Segment.Value(r.body), []byte("(")) {
		return ""
	}
	text.Segment = text.Segment.WithStop(text.Segment.Stop - 1)
	return "("
}

func (r *resolver) equation(node *equation) {
	r.document.HasMath = true
	class := "equation"
	if node.set.LastRow {
		class += " last-row"
	}
	markup := `<div class="` + class + `"` + r.lineAttribute(node) + `><div class="formula" tabindex="0">` + node.set.MathML + `</div>`
	if number := node.set.Number; number != "" {
		markup += `<span class="number">(` + html.EscapeString(number) + `)</span>`
	}
	replace(node, &blockFragment{html: markup + "</div>\n"})
}
