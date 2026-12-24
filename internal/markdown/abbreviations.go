package markdown

import (
	"regexp"

	"github.com/yuin/goldmark/ast"
)

const abbreviationCloses = "</abbr>"

var abbreviationOpens = regexp.MustCompile(`^<abbr\s+title="([^"]*)"\s*>$`)

// The wrapper is what the pointer meets, so the browser's own tooltip for title
// never doubles the one the stylesheet draws.
func (r *resolver) abbreviate(node *ast.RawHTML) error {
	if r.edition == Feed {
		return nil
	}
	tag := string(node.Segments.Value(r.body))
	if match := abbreviationOpens.FindStringSubmatch(tag); match != nil {
		if r.abbreviation != nil {
			return r.failuref(node.Segments.At(0).Start, "an abbreviation cannot contain another")
		}
		r.abbreviation = node
		replace(node, &inlineFragment{html: `<span class="abbr" tabindex="0" data-title="` + match[1] + `">` + tag})
	}
	if tag == abbreviationCloses && r.abbreviation != nil {
		r.abbreviation = nil
		replace(node, &inlineFragment{html: tag + "</span>"})
	}
	return nil
}

func (r *resolver) rejectOpenAbbreviation() error {
	if r.abbreviation == nil {
		return nil
	}
	return r.failuref(r.abbreviation.Segments.At(0).Start, "the abbreviation never closes")
}
