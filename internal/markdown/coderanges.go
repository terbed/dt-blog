package markdown

import (
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type CodeRange struct {
	Start     int
	Stop      int
	Delimited bool
}

func (c CodeRange) Contains(position int) bool { return c.Start <= position && position < c.Stop }

func CodeRanges(body string) []CodeRange {
	fences := &fenceRecorder{BlockParser: parser.NewFencedCodeBlockParser(), closed: map[ast.Node]bool{}}
	root := newParser(util.Prioritized(fences, beforeDefaultFences)).Parse(text.NewReader([]byte(body)))
	var ranges []CodeRange
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := node.(type) {
		case *ast.CodeSpan:
			first, isText := node.FirstChild().(*ast.Text)
			last, endsInText := node.LastChild().(*ast.Text)
			if isText && endsInText {
				ranges = append(ranges, CodeRange{Start: first.Segment.Start, Stop: last.Segment.Stop, Delimited: true})
			}
			return ast.WalkSkipChildren, nil
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			if lines := node.Lines(); lines.Len() > 0 {
				ranges = append(ranges, CodeRange{Start: lines.At(0).Start, Stop: lines.At(lines.Len() - 1).Stop, Delimited: fences.closed[node]})
			}
		}
		return ast.WalkContinue, nil
	})
	return ranges
}

const beforeDefaultFences = 699

type fenceRecorder struct {
	parser.BlockParser
	closed map[ast.Node]bool
}

// Continue is the only place that tells a closing fence from the end of the text or of a quotation.
func (r *fenceRecorder) Continue(node ast.Node, reader text.Reader, context parser.Context) parser.State {
	state := r.BlockParser.Continue(node, reader, context)
	r.closed[node] = state == parser.Close
	return state
}
