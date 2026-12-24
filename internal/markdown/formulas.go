package markdown

import (
	"github.com/yuin/goldmark/ast"

	"terbe.dev/site/internal/blog"
)

type Formula struct {
	Source  string
	Display bool
	File    string
	Line    int
}

func (r *Renderer) Formulas(source blog.Source) []Formula {
	root, resolver := r.parse(source)
	var formulas []Formula
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch node := node.(type) {
		case *formula:
			if entering {
				formulas = append(formulas, Formula{Source: node.source, File: source.File, Line: resolver.line(node.position)})
			}
		case *equation:
			if entering && node.closed {
				formulas = append(formulas, Formula{Source: node.source(resolver.body), Display: true, File: source.File, Line: resolver.line(resolver.position(node))})
			}
		}
		return ast.WalkContinue, nil
	})
	return formulas
}
