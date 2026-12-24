package content

import (
	"fmt"
	"regexp"
	"strings"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/typography"
)

const spanBoundary = "\uE000"

var inlinePattern = regexp.MustCompile(`\*\*(.+?)\*\*|\[([^\]]+)\]\(([^)\s]+)\)`)

// A quote opens or closes according to what stands beside it, so the text is
// smartened whole. The boundary, a character no one writes, shows where to cut.
func smartenSpans(text cv.Text) {
	plain := make([]string, len(text))
	for index, span := range text {
		plain[index] = span.Text
	}
	smart := strings.Split(typography.Smarten(strings.Join(plain, spanBoundary)), spanBoundary)
	for index := range text {
		text[index].Text = smart[index]
	}
}

func parseInline(source string) (cv.Text, error) {
	source = strings.Join(strings.Fields(source), " ")
	var text cv.Text
	position := 0
	for _, match := range inlinePattern.FindAllStringSubmatchIndex(source, -1) {
		if match[0] > position {
			text = append(text, cv.Span{Text: source[position:match[0]]})
		}
		if match[2] >= 0 {
			text = append(text, cv.Span{Text: source[match[2]:match[3]], Strong: true})
		} else {
			text = append(text, cv.Span{Text: source[match[4]:match[5]], URL: source[match[6]:match[7]]})
		}
		position = match[1]
	}
	if position < len(source) {
		text = append(text, cv.Span{Text: source[position:]})
	}
	if plain := text.String(); strings.ContainsAny(plain, "*`") || strings.Contains(plain, "](") {
		return nil, fmt.Errorf("only **bold** and [links](url) work here: %q", plain)
	}
	smartenSpans(text)
	return text, nil
}
