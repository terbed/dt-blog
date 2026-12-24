package markdown

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	extensions "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

type nodeRenderer struct {
	edition Edition
}

func (r *nodeRenderer) RegisterFuncs(register renderer.NodeRendererFuncRegisterer) {
	register.Register(kindBlockFragment, renderBlockFragment)
	register.Register(kindInlineFragment, renderInlineFragment)
	register.Register(kindCallout, renderCallout)
	register.Register(extensions.KindTaskCheckBox, renderTask)
	if r.edition == Feed {
		return
	}
	register.Register(ast.KindHeading, renderHeading)
	register.Register(kindNote, renderNote)
	register.Register(kindNoteParagraph, renderNoteParagraph)
	register.Register(extensions.KindTable, renderTable)
}

func renderBlockFragment(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString(node.(*blockFragment).html)
	}
	return ast.WalkSkipChildren, nil
}

func renderInlineFragment(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		fragment := node.(*inlineFragment)
		_, _ = w.WriteString(fragment.html + fragment.tail)
	}
	return ast.WalkSkipChildren, nil
}

func renderHeading(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	heading := node.(*ast.Heading)
	id, _ := heading.AttributeString("id")
	if !entering {
		_, _ = fmt.Fprintf(w, `</span><a class="anchor" href="#%s" aria-label="Link to this section">§</a></h%d>`+"\n", id, heading.Level)
		return ast.WalkContinue, nil
	}
	_, _ = fmt.Fprintf(w, "<h%d", heading.Level)
	html.RenderAttributes(w, heading, html.HeadingAttributeFilter)
	_, _ = fmt.Fprintf(w, ` aria-labelledby="%[1]s:text"><span id="%[1]s:text">`, id)
	return ast.WalkContinue, nil
}

func renderCallout(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</div></aside>\n")
		return ast.WalkContinue, nil
	}
	_, _ = fmt.Fprintf(w, `<aside class="callout" role="note" aria-label="%s"`, node.(*callout).label)
	html.RenderAttributes(w, node, html.GlobalAttributeFilter)
	_, _ = fmt.Fprintf(w, "><p class=\"label\">%s</p><div>\n", node.(*callout).label)
	return ast.WalkContinue, nil
}

func renderNote(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</span>")
		return ast.WalkContinue, nil
	}
	number := node.(*note).number
	_, _ = fmt.Fprintf(w, `<span class="note" id="note.%[1]d" role="note" popover><span class="note-number">[%[1]d]</span>`, number)
	return ast.WalkContinue, nil
}

func renderNoteParagraph(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_, _ = w.WriteString("<span>")
	} else {
		_, _ = w.WriteString("</span>")
	}
	return ast.WalkContinue, nil
}

func renderTable(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</table></div>\n")
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString(`<div class="table" tabindex="0"`)
	html.RenderAttributes(w, node, html.GlobalAttributeFilter)
	_, _ = w.WriteString("><table>\n")
	return ast.WalkContinue, nil
}

func renderTask(w util.BufWriter, _ []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	if node.(*extensions.TaskCheckBox).IsChecked {
		_, _ = w.WriteString(`<span class="task" role="img" aria-label="Done">[x]</span> `)
	} else {
		_, _ = w.WriteString(`<span class="task" role="img" aria-label="To do">[ ]</span> `)
	}
	return ast.WalkContinue, nil
}
