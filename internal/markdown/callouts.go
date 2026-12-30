package markdown

import (
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
)

var (
	kindCallout   = ast.NewNodeKind("Callout")
	calloutMarker = regexp.MustCompile(`^\[!([A-Za-z]+)\]\s*$`)
)

var calloutLabels = []string{"TLDR", "REMARK", "CAVEAT", "TAKEAWAY", "QUESTION"}

type callout struct {
	ast.BaseBlock
	label string
}

func (n *callout) Kind() ast.NodeKind            { return kindCallout }
func (n *callout) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

func (r *resolver) blockquote(quote *ast.Blockquote) (ast.Node, error) {
	first, isParagraph := quote.FirstChild().(*ast.Paragraph)
	if !isParagraph {
		return quote, nil
	}
	marker := first.Lines().At(0)
	match := calloutMarker.FindSubmatch(marker.Value(r.body))
	if match == nil {
		return quote, nil
	}
	label := strings.ToUpper(string(match[1]))
	if !slices.Contains(calloutLabels, label) {
		return nil, r.failuref(marker.Start, "unknown callout [!%s]: the kinds are %s", match[1], strings.Join(calloutLabels, ", "))
	}
	for child := first.FirstChild(); child != nil; {
		next := child.NextSibling()
		if text, isText := child.(*ast.Text); isText && text.Segment.Start < marker.Stop {
			first.RemoveChild(first, child)
		}
		child = next
	}
	replacement := &callout{label: label}
	r.tagLine(replacement, marker.Start)
	replace(quote, replacement)
	moveChildren(quote, replacement)
	if first.ChildCount() == 0 {
		replacement.RemoveChild(replacement, first)
	}
	return replacement, nil
}
