package markdown

import "github.com/yuin/goldmark/ast"

var (
	kindBlockFragment  = ast.NewNodeKind("BlockFragment")
	kindInlineFragment = ast.NewNodeKind("InlineFragment")
)

type blockFragment struct {
	ast.BaseBlock
	html string
}

func (n *blockFragment) Kind() ast.NodeKind            { return kindBlockFragment }
func (n *blockFragment) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type inlineFragment struct {
	ast.BaseInline
	html string
	tail string
}

func (n *inlineFragment) Kind() ast.NodeKind            { return kindInlineFragment }
func (n *inlineFragment) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

func replace(old, new ast.Node) {
	old.Parent().ReplaceChild(old.Parent(), old, new)
}
