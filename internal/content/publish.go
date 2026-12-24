package content

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"

	"terbe.dev/site/internal/blog"
)

var (
	headPattern    = regexp.MustCompile(`\A---\r?\n(?s:.*?\n)---(?:\r?\n|\z)`)
	draftPattern   = regexp.MustCompile(`(?m)^draft[ \t]*:[ \t]+[^\s#][^\r\n]*\r?\n`)
	datePattern    = regexp.MustCompile(`(?m)^date[ \t]*:[ \t]+["']?(\d{4}-\d{2}-\d{2})`)
	summaryPattern = regexp.MustCompile(`(?m)^summary[ \t]*:`)
)

type Publication struct {
	Text        []byte
	RemovedLine int
}

func Publish(file string, text []byte, on blog.Date) (Publication, error) {
	head := headPattern.Find(text)
	drafts, dates := draftPattern.FindAllIndex(head, -1), datePattern.FindAllSubmatchIndex(head, -1)
	if len(drafts) != 1 || len(dates) != 1 {
		return Publication{}, fmt.Errorf("%s:1: the front matter needs date: and draft: true, each once and on a line of its own", file)
	}
	draft, date := drafts[0], dates[0][2:]
	published := bytes.Clone(text)
	copy(published[date[0]:date[1]], on.String())
	return Publication{Text: slices.Delete(published, draft[0], draft[1]), RemovedLine: lineAt(text, draft[0])}, nil
}

func SummaryLine(text []byte) int {
	summary := summaryPattern.FindIndex(headPattern.Find(text))
	if summary == nil {
		return 1
	}
	return lineAt(text, summary[0])
}

func lineAt(text []byte, offset int) int { return 1 + bytes.Count(text[:offset], []byte("\n")) }
