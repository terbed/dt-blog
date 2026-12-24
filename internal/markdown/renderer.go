package markdown

import (
	"bytes"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/citation"
	"terbe.dev/site/internal/highlight"
	"terbe.dev/site/internal/mathml"
	"terbe.dev/site/internal/media"
	"terbe.dev/site/internal/typography"
)

type Edition int

const (
	Web Edition = iota
	Feed
)

type Math interface {
	Inline(source string) (mathml.Inline, error)
	Display(source string) (mathml.Equation, error)
}

type Code interface {
	Highlight(language, source string, marked []highlight.LineRange) (string, error)
}

type Media interface {
	Figure(url string) (media.Figure, error)
}

type References interface {
	Find(key string) (reference citation.Reference, label string, found bool)
}

type RendererConfig struct {
	Edition     Edition
	SourceLines bool
}

type RendererDeps struct {
	Math       Math
	Typst      Math
	Code       Code
	Media      Media
	References References
}

type Renderer struct {
	edition     Edition
	sourceLines bool
	math        Math
	typst       Math
	code        Code
	media       Media
	references  References
	parser      parser.Parser
	renderer    renderer.Renderer
}

func NewRenderer(cfg *RendererConfig, deps *RendererDeps) *Renderer {
	return &Renderer{
		edition: cfg.Edition, sourceLines: cfg.SourceLines,
		math: deps.Math, typst: deps.Typst, code: deps.Code, media: deps.Media, references: deps.References,
		parser: newParser(), renderer: newHTMLRenderer(cfg.Edition),
	}
}

func (r *Renderer) Render(source blog.Source) (Document, error) {
	root, resolver := r.parse(source)
	if err := resolver.resolve(root); err != nil {
		return Document{}, err
	}
	var out bytes.Buffer
	if err := r.renderer.Render(&out, resolver.body, root); err != nil {
		return Document{}, err
	}
	document := resolver.document
	document.HTML = out.String()
	document.References = resolver.citedReferences()
	for _, passage := range document.Passages {
		document.Words += countWords(passage.Text)
	}
	return document, nil
}

func countWords(text string) int {
	words := 0
	for _, field := range strings.Fields(text) {
		if strings.ContainsFunc(field, func(character rune) bool { return unicode.IsLetter(character) || unicode.IsDigit(character) }) {
			words++
		}
	}
	return words
}

func (r *Renderer) parse(source blog.Source) (ast.Node, *resolver) {
	math := r.math
	if source.Notation == blog.Typst {
		math = r.typst
	}
	body := []byte(source.Markdown)
	return r.parser.Parse(text.NewReader(body)), &resolver{
		Renderer: r, math: math, file: source.File, firstLine: source.FirstLine, body: body, slugs: map[string]bool{},
	}
}

func newParser(more ...util.PrioritizedValue) parser.Parser {
	blocks := append(parser.DefaultBlockParsers(),
		util.Prioritized(&equationParser{}, 650),
		util.Prioritized(extension.NewFootnoteBlockParser(), 999),
	)
	blocks = append(blocks, more...)
	inlines := append(parser.DefaultInlineParsers(),
		util.Prioritized(&formulaParser{}, 90),
		util.Prioritized(extension.NewFootnoteParser(), 101),
		util.Prioritized(&citationParser{}, 150),
		util.Prioritized(extension.NewTaskCheckBoxParser(), 0),
		util.Prioritized(extension.NewStrikethroughParser(), 500),
		util.Prioritized(extension.NewLinkifyParser(), 999),
	)
	inlines = append(inlines, typography.Parsers()...)
	paragraphs := append(parser.DefaultParagraphTransformers(),
		util.Prioritized(extension.NewTableParagraphTransformer(), 200),
	)
	return parser.NewParser(
		parser.WithBlockParsers(blocks...),
		parser.WithInlineParsers(inlines...),
		parser.WithParagraphTransformers(paragraphs...),
		parser.WithASTTransformers(
			util.Prioritized(extension.NewTableASTTransformer(), 0),
			util.Prioritized(extension.NewFootnoteASTTransformer(), 999),
		),
	)
}

func newHTMLRenderer(edition Edition) renderer.Renderer {
	nodes := []util.PrioritizedValue{
		util.Prioritized(&nodeRenderer{edition: edition}, 100),
		util.Prioritized(extension.NewTableHTMLRenderer(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)), 500),
		util.Prioritized(extension.NewStrikethroughHTMLRenderer(), 500),
		util.Prioritized(extension.NewFootnoteHTMLRenderer(), 500),
		util.Prioritized(html.NewRenderer(html.WithUnsafe()), 1000),
	}
	return renderer.NewRenderer(renderer.WithNodeRenderers(nodes...))
}

func ancestor(node ast.Node, kind ast.NodeKind) ast.Node {
	for current := node; current != nil; current = current.Parent() {
		if current.Kind() == kind {
			return current
		}
	}
	return nil
}
