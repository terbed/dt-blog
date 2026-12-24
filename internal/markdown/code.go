package markdown

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"

	"terbe.dev/site/internal/highlight"
)

var (
	infoPattern      = regexp.MustCompile(`^([\w+#-]*)((?:\s+[a-z]+="[^"]*")*)\s*$`)
	attributePattern = regexp.MustCompile(`([a-z]+)="([^"]*)"`)
	rangePattern     = regexp.MustCompile(`^(\d+)(?:-(\d+))?$`)
)

type codeInfo struct {
	language string
	title    string
	marked   []highlight.LineRange
}

func parseCodeInfo(info string) (codeInfo, error) {
	match := infoPattern.FindStringSubmatch(info)
	if match == nil {
		return codeInfo{}, fmt.Errorf("cannot read the code fence %q", info)
	}
	parsed := codeInfo{language: match[1]}
	for _, attribute := range attributePattern.FindAllStringSubmatch(match[2], -1) {
		switch name, value := attribute[1], attribute[2]; name {
		case "title":
			parsed.title = value
		case "hl":
			marked, err := parseLineRanges(value)
			if err != nil {
				return codeInfo{}, err
			}
			parsed.marked = marked
		default:
			return codeInfo{}, fmt.Errorf("unknown code fence attribute %q", name)
		}
	}
	return parsed, nil
}

func parseLineRanges(text string) ([]highlight.LineRange, error) {
	var ranges []highlight.LineRange
	for _, part := range strings.Split(text, ",") {
		match := rangePattern.FindStringSubmatch(strings.TrimSpace(part))
		if match == nil {
			return nil, fmt.Errorf("%q is not a line or a range such as 4-5", part)
		}
		first, _ := strconv.Atoi(match[1])
		last := first
		if match[2] != "" {
			last, _ = strconv.Atoi(match[2])
		}
		ranges = append(ranges, highlight.LineRange{First: first, Last: last})
	}
	return ranges, nil
}

func (r *resolver) codeBlock(node *ast.FencedCodeBlock) error {
	position := r.position(node)
	description := ""
	if node.Info != nil {
		description = string(node.Info.Segment.Value(r.body))
	}
	info, err := parseCodeInfo(description)
	if err != nil {
		return r.failure(position, err)
	}
	source := string(node.Lines().Value(r.body))
	markup, err := r.code.Highlight(info.language, source, info.marked)
	if err != nil {
		return r.failure(position, err)
	}
	pre := `<pre tabindex="0"><code>` + markup + `</code></pre>`
	line := r.lineAttribute(node)
	if info.title == "" {
		replace(node, &blockFragment{html: `<div class="code"` + line + `>` + pre + "</div>\n"})
		return nil
	}
	title := html.EscapeString(info.title)
	replace(node, &blockFragment{html: `<figure class="code"` + line + `><figcaption>` + title + `</figcaption>` + pre + "</figure>\n"})
	return nil
}
