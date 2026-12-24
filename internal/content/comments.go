package content

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"terbe.dev/site/internal/markdown"
)

var (
	commentMarkPattern = regexp.MustCompile(commentOpens + "|" + commentCloses)
	blankLinesPattern  = regexp.MustCompile(`\n{3,}`)
)

const (
	commentOpens  = "<!--"
	commentCloses = "-->"
)

type span struct{ start, stop int }

type commentHider struct {
	file      string
	firstLine int
}

// hide cuts one comment at a time and parses again, because what a
// comment holds can change what the text after it means.
func (h commentHider) hide(body string) (blanked, published string, err error) {
	var prose []string
	blanked, settled := body, 0
	for {
		comment, found, err := h.find(blanked)
		if err != nil {
			return "", "", err
		}
		if !found {
			break
		}
		if comment.start < settled {
			return "", "", h.failure(blanked, comment.start, "taking a comment out here makes another one")
		}
		prose = append(prose, blanked[settled:comment.start])
		breaks := strings.Repeat("\n", strings.Count(blanked[comment.start:comment.stop], "\n"))
		blanked = blanked[:comment.start] + breaks + blanked[comment.stop:]
		settled = comment.start + len(breaks)
	}
	if len(prose) == 0 {
		return body, body, nil
	}
	published = joinProse(append(prose, blanked[settled:]))
	if _, found, err := h.find(published); found || err != nil {
		return "", "", h.failure(body, strings.Index(body, commentOpens), "without this comment and the ones after it, the published source would show another; put each on lines of its own")
	}
	return blanked, published, nil
}

func (h commentHider) find(text string) (comment span, found bool, err error) {
	marks := commentMarkPattern.FindAllStringIndex(text, -1)
	if len(marks) == 0 {
		return span{}, false, nil
	}
	code := markdown.CodeRanges(text)
	for _, mark := range marks {
		start, stop := mark[0], mark[1]
		opens := text[start:stop] == commentOpens
		if index := slices.IndexFunc(code, func(c markdown.CodeRange) bool { return c.Contains(start) }); index >= 0 {
			if opens && !code[index].Delimited {
				return span{}, false, h.failure(text, start, "this comment is in a code block without a closing fence; fence it to show it, or move it out to hide it")
			}
			continue
		}
		if !opens {
			return span{}, false, h.failure(text, start, "--> closes no comment; if it is not one, write it as code")
		}
		inside, _, closed := strings.Cut(text[stop:], commentCloses)
		if !closed {
			return span{}, false, h.failure(text, start, "this comment never closes")
		}
		if strings.Contains(inside, commentOpens) {
			return span{}, false, h.failure(text, start, "another comment opens before this one closes")
		}
		return span{start: start, stop: stop + len(inside) + len(commentCloses)}, true, nil
	}
	return span{}, false, nil
}

func (h commentHider) failure(text string, position int, problem string) error {
	return &markdown.Error{File: h.file, Line: h.firstLine + strings.Count(text[:position], "\n"), Err: errors.New(problem)}
}

func joinProse(prose []string) string {
	out := prose[0]
	for _, text := range prose[1:] {
		seam := len(strings.TrimRight(out, "\n"))
		body := strings.TrimLeft(text, "\n")
		gap := out[seam:] + text[:len(text)-len(body)]
		out = out[:seam] + blankLinesPattern.ReplaceAllString(gap, "\n\n") + body
	}
	return strings.TrimRight(out, "\n") + "\n"
}
