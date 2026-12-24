package markdown

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark/ast"
	footnote "github.com/yuin/goldmark/extension/ast"
)

var (
	kindNote          = ast.NewNodeKind("Note")
	kindNoteParagraph = ast.NewNodeKind("NoteParagraph")
)

// A line may break before any <button>. The joiner forbids that after text, and
// leaves a word too long for the line free to break inside. It has no effect
// after <math>, so a short formula moves in with the marker.
const wordJoiner = "\u2060"

type note struct {
	ast.BaseInline
	number int
}

func (n *note) Kind() ast.NodeKind            { return kindNote }
func (n *note) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

type noteParagraph struct{ ast.BaseInline }

func (n *noteParagraph) Kind() ast.NodeKind            { return kindNoteParagraph }
func (n *noteParagraph) Dump(source []byte, level int) { ast.DumpHelper(n, source, level, nil, nil) }

func (r *resolver) moveNotesIntoText(root ast.Node) error {
	definitions := map[int]*footnote.Footnote{}
	var list ast.Node
	links := map[int]*footnote.FootnoteLink{}
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch node := node.(type) {
		case *footnote.FootnoteList:
			list = node
		case *footnote.Footnote:
			definitions[node.Index] = node
		case *footnote.FootnoteLink:
			if links[node.Index] == nil {
				links[node.Index] = node
			}
		}
		return ast.WalkContinue, nil
	})
	if list == nil {
		return nil
	}
	for index, link := range links {
		if link.Parent() == nil || ancestor(link, footnote.KindFootnote) != nil {
			return r.failuref(r.position(definitions[index]), "a note cannot be cited from inside another note")
		}
		note, err := r.note(definitions[index])
		if err != nil {
			return err
		}
		link.Parent().InsertAfter(link.Parent(), link, note)
	}
	list.Parent().RemoveChild(list.Parent(), list)
	return nil
}

func (r *resolver) note(definition *footnote.Footnote) (*note, error) {
	note := &note{number: definition.Index}
	for block := definition.FirstChild(); block != nil; block = block.NextSibling() {
		if block.Kind() != ast.KindParagraph && block.Kind() != ast.KindTextBlock {
			return nil, r.failuref(r.position(definition), "a note holds paragraphs only, not a %s", block.Kind())
		}
		paragraph := &noteParagraph{}
		moveChildren(block, paragraph)
		note.AppendChild(note, paragraph)
	}
	return note, nil
}

func (r *resolver) noteLink(link *footnote.FootnoteLink) {
	next := link.NextSibling()
	if note, isNote := next.(*note); isNote {
		next = note.NextSibling()
	}
	marker := fmt.Sprintf(`<a class="note-link" href="#note.%[1]d">[%[1]d]</a><button class="note-link" popovertarget="note.%[1]d">[%[1]d]</button>`, link.Index)
	if formula, isFragment := link.PreviousSibling().(*inlineFragment); isFragment {
		marker, formula.tail = formula.tail+marker, ""
	}
	replace(link, &inlineFragment{html: unbroken(wordJoiner + marker + r.takeClosing(next))})
}

func moveChildren(from, to ast.Node) {
	for child := from.FirstChild(); child != nil; {
		next := child.NextSibling()
		if child.Kind() != footnote.KindFootnoteBacklink {
			to.AppendChild(to, child)
		}
		child = next
	}
}

func (r *resolver) rejectUndefinedNote(node *ast.Text) error {
	end := node.Segment.Stop
	if !bytes.HasSuffix(node.Segment.Value(r.body), []byte("[")) || !bytes.HasPrefix(r.body[end:], []byte("^")) {
		return nil
	}
	label, _, closed := bytes.Cut(r.body[end+1:], []byte("]"))
	if !closed || bytes.ContainsAny(label, " \n") {
		return nil
	}
	return r.failure(end, fmt.Errorf("note [^%s] is not defined", label))
}
