package markdown

import (
	"bytes"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	extensions "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const lineAttributeName = "data-line"

type resolver struct {
	*Renderer
	math      Math
	file      string
	firstLine int
	body      []byte
	slugs     map[string]bool
	cited     map[string]*CitedReference
	document  Document

	abbreviation *ast.RawHTML
}

func (r *resolver) resolve(root ast.Node) error {
	if r.edition == Web {
		if err := r.moveNotesIntoText(root); err != nil {
			return err
		}
	}
	if err := r.typesetMath(root); err != nil {
		return err
	}
	r.collectPassages(root)
	if err := r.resolveChildren(root); err != nil {
		return err
	}
	return r.rejectOpenAbbreviation()
}

func (r *resolver) resolveChildren(parent ast.Node) error {
	for child := parent.FirstChild(); child != nil; {
		next := child.NextSibling()
		if err := r.resolveNode(child); err != nil {
			return err
		}
		child = next
	}
	return nil
}

func (r *resolver) resolveNode(node ast.Node) error {
	if node.Type() == ast.TypeBlock {
		r.tagLine(node, r.position(node))
	}
	switch node := node.(type) {
	case *formula:
		r.formula(node)
		return nil
	case *equation:
		r.equation(node)
		return nil
	case *extensions.FootnoteLink:
		if r.edition == Web {
			r.noteLink(node)
		}
		return nil
	case *citationNode:
		return r.citation(node)
	case *ast.FencedCodeBlock:
		return r.codeBlock(node)
	case *ast.Image:
		return r.image(node)
	case *ast.Blockquote:
		resolved, err := r.blockquote(node)
		if err != nil {
			return err
		}
		return r.resolveChildren(resolved)
	case *ast.Heading:
		if node.Level == 1 {
			return r.failuref(r.position(node), "headings start at ##; # is the title")
		}
	case *ast.Text:
		return r.rejectUndefinedNote(node)
	case *ast.RawHTML:
		r.collectRawLinks(node.Segments)
		return r.abbreviate(node)
	case *ast.HTMLBlock:
		r.collectRawLinks(node.Lines())
	case *ast.Link:
		r.document.Links = append(r.document.Links, Link{Target: string(node.Destination), Line: r.line(r.position(node))})
	}
	return r.resolveChildren(node)
}

var rawLink = regexp.MustCompile(`\s(?:href|src|action)="([^"]*)"`)

func (r *resolver) collectRawLinks(lines *text.Segments) {
	for index := range lines.Len() {
		line := lines.At(index)
		for _, match := range rawLink.FindAllSubmatch(line.Value(r.body), -1) {
			r.document.Links = append(r.document.Links, Link{Target: html.UnescapeString(string(match[1])), Line: r.line(line.Start)})
		}
	}
}

func (r *resolver) collectPassages(root ast.Node) {
	anchor := ""
	_ = ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || node.Type() != ast.TypeBlock {
			return ast.WalkContinue, nil
		}
		text := ""
		switch node := node.(type) {
		case *ast.Heading:
			text = r.plainText(node)
			anchor = r.slug(text)
			node.SetAttributeString("id", []byte(anchor))
			r.document.Headings = append(r.document.Headings, Heading{Level: node.Level, ID: anchor, Text: text})
		case *ast.Paragraph, *ast.TextBlock, *extensions.TableCell:
			text = r.plainText(node)
		case *equation:
			text = node.set.Text
			if node.set.Number != "" {
				text += " (" + node.set.Number + ")"
			}
		case *ast.FencedCodeBlock:
			text = string(node.Lines().Value(r.body))
		default:
			return ast.WalkContinue, nil
		}
		if text = strings.Join(strings.Fields(text), " "); text != "" {
			r.document.Passages = append(r.document.Passages, Passage{Anchor: anchor, Line: r.line(r.position(node)), Text: text})
		}
		return ast.WalkSkipChildren, nil
	})
}

func (r *resolver) plainText(node ast.Node) string {
	var out strings.Builder
	_ = ast.Walk(node, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch node := node.(type) {
		case *ast.Text:
			out.Write(util.UnescapePunctuations(node.Segment.Value(r.body)))
			if node.SoftLineBreak() || node.HardLineBreak() {
				out.WriteByte(' ')
			}
		case *ast.String:
			out.WriteString(html.UnescapeString(string(node.Value)))
		case *ast.AutoLink:
			out.Write(node.Label(r.body))
		case *formula:
			out.WriteString(node.set.Text)
		case *note:
			out.WriteString(" ")
		}
		return ast.WalkContinue, nil
	})
	return out.String()
}

func (r *resolver) slug(text string) string {
	var slug strings.Builder
	for _, character := range strings.ToLower(text) {
		switch {
		case unicode.IsLetter(character), unicode.IsDigit(character), character == '-', character == '_':
			slug.WriteRune(character)
		case unicode.IsSpace(character):
			slug.WriteByte('-')
		}
	}
	base := slug.String()
	unique := base
	for repeats := 1; r.slugs[unique]; repeats++ {
		unique = fmt.Sprintf("%s-%d", base, repeats)
	}
	r.slugs[unique] = true
	return unique
}

func (r *resolver) position(node ast.Node) int {
	for current := node; current != nil; current = current.Parent() {
		if position, found := firstPosition(current); found {
			return position
		}
	}
	return 0
}

func firstPosition(node ast.Node) (position int, found bool) {
	switch node := node.(type) {
	case *ast.Text:
		return node.Segment.Start, true
	case *ast.FencedCodeBlock:
		if node.Info != nil {
			return node.Info.Segment.Start, true
		}
	}
	if node.Type() == ast.TypeBlock && node.Lines().Len() > 0 {
		return node.Lines().At(0).Start, true
	}
	if node.HasChildren() {
		return firstPosition(node.FirstChild())
	}
	return 0, false
}

func (r *resolver) line(position int) int {
	return r.firstLine + bytes.Count(r.body[:position], []byte("\n"))
}

func (r *resolver) tagLine(node ast.Node, position int) {
	if r.sourceLines {
		node.SetAttributeString(lineAttributeName, []byte(strconv.Itoa(r.line(position))))
	}
}

func (r *resolver) lineAttribute(node ast.Node) string {
	if !r.sourceLines {
		return ""
	}
	return fmt.Sprintf(` %s="%d"`, lineAttributeName, r.line(r.position(node)))
}

func (r *resolver) failure(position int, err error) error {
	return &Error{File: r.file, Line: r.line(position), Err: err}
}

func (r *resolver) failuref(position int, format string, arguments ...any) error {
	return r.failure(position, fmt.Errorf(format, arguments...))
}
