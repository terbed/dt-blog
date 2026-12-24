package markdown

import (
	"cmp"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var (
	kindCitation    = ast.NewNodeKind("Citation")
	citationPattern = regexp.MustCompile(`^\[(@[\w:.-]+(?:,[^\];@]*)?(?:;\s*@[\w:.-]+(?:,[^\];@]*)?)*)\](?:[^(]|$)`)
)

type cited struct {
	key     string
	locator string
}

type citationNode struct {
	ast.BaseInline
	works    []cited
	position int
}

func (n *citationNode) Kind() ast.NodeKind            { return kindCitation }
func (n *citationNode) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type citationParser struct{}

func (p *citationParser) Trigger() []byte { return []byte{'['} }

func (p *citationParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, segment := block.PeekLine()
	match := citationPattern.FindSubmatch(line)
	if match == nil {
		return nil
	}
	node := &citationNode{position: segment.Start}
	for _, work := range strings.Split(string(match[1]), ";") {
		key, locator, _ := strings.Cut(strings.TrimSpace(work), ",")
		node.works = append(node.works, cited{key: strings.TrimPrefix(key, "@"), locator: strings.TrimSpace(locator)})
	}
	block.Advance(len(match[1]) + 2)
	return node
}

func (r *resolver) citation(node *citationNode) error {
	var works []string
	for _, work := range node.works {
		reference, label, found := r.references.Find(work.key)
		if !found {
			return r.failuref(node.position, "unknown citation @%s", work.key)
		}
		entry := r.cite(reference.Key, CitedReference{Reference: reference, Label: label})
		occurrence := fmt.Sprintf("cite.%s.%d", label, len(entry.Citations)+1)
		entry.Citations = append(entry.Citations, occurrence)
		text := html.EscapeString(label)
		if work.locator != "" {
			text += ", " + html.EscapeString(strings.ReplaceAll(work.locator, "p. ", "p.\u00a0"))
		}
		works = append(works, fmt.Sprintf(`<a class="cite" id="%s" href="#ref.%s">[%s]</a>`, occurrence, label, text))
	}
	replace(node, &inlineFragment{html: strings.Join(works, " ")})
	return nil
}

func (r *resolver) cite(key string, first CitedReference) *CitedReference {
	if r.cited == nil {
		r.cited = map[string]*CitedReference{}
	}
	if r.cited[key] == nil {
		r.cited[key] = &first
	}
	return r.cited[key]
}

func (r *resolver) citedReferences() []CitedReference {
	var references []CitedReference
	for _, reference := range r.cited {
		references = append(references, *reference)
	}
	slices.SortFunc(references, func(a, b CitedReference) int { return cmp.Compare(a.Label, b.Label) })
	return references
}
