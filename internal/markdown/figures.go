package markdown

import (
	"fmt"
	"html"
	"regexp"

	"github.com/yuin/goldmark/ast"

	"terbe.dev/site/internal/media"
	"terbe.dev/site/internal/typography"
)

var labelledBy = regexp.MustCompile(`aria-labelledby="[^"]*"`)

func (r *resolver) image(node *ast.Image) error {
	position := r.position(node)
	figure, err := r.media.Figure(string(node.Destination))
	if err != nil {
		return r.failure(position, err)
	}
	alt := html.EscapeString(r.plainText(node))
	if alt == "" {
		return r.failuref(position, "image %s has no alternative text", node.Destination)
	}
	paragraph := node.Parent()
	if paragraph.Kind() != ast.KindParagraph || paragraph.ChildCount() != 1 {
		if figure.Kind == media.Drawing {
			return r.failuref(position, "drawing %s must stand alone in its paragraph", node.Destination)
		}
		replace(node, &inlineFragment{html: imageTag(node, figure, alt)})
		return nil
	}
	picture := imageTag(node, figure, alt)
	switch figure.Kind {
	case media.Raster:
		picture = `<a href="` + html.EscapeString(string(node.Destination)) + `">` + picture + `</a>`
	case media.Drawing:
		picture = `<div class="drawing" tabindex="0">` + labelledBy.ReplaceAllString(figure.Markup, `aria-label="`+alt+`"`) + `</div>`
	}
	markup := `<figure` + r.lineAttribute(paragraph) + `>` + picture
	if len(node.Title) > 0 {
		markup += "<figcaption>" + html.EscapeString(typography.Smarten(string(node.Title))) + "</figcaption>"
	}
	replace(paragraph, &blockFragment{html: markup + "</figure>\n"})
	return nil
}

func imageTag(node *ast.Image, figure media.Figure, alt string) string {
	class := ""
	if figure.OnPaper {
		class = ` class="paper"`
	}
	return fmt.Sprintf(`<img%s src="%s" alt="%s" width="%d" height="%d" loading="lazy" decoding="async">`,
		class, html.EscapeString(string(node.Destination)), alt, figure.Width, figure.Height)
}
