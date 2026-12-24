package outline

import (
	"strings"

	"terbe.dev/site/internal/markdown"
)

const (
	sectionLevel    = 2
	subsectionLevel = 3
	wrappedLines    = 4
)

type Entry struct {
	Branch  string
	Rail    string
	Columns int
	ID      string
	Text    string
}

func Sections(headings []markdown.Heading) int {
	sections := 0
	for _, heading := range headings {
		if heading.Level == sectionLevel {
			sections++
		}
	}
	return sections
}

func Tree(headings []markdown.Heading) []Entry {
	var listed []markdown.Heading
	for _, heading := range headings {
		if heading.Level == sectionLevel || heading.Level == subsectionLevel {
			listed = append(listed, heading)
		}
	}
	var entries []Entry
	for index, heading := range listed {
		following := listed[index+1:]
		branch, rail := "├── ", "│   "
		if isLast(heading.Level, following) {
			branch, rail = "└── ", "    "
		}
		if heading.Level == subsectionLevel {
			parent := "│   "
			if isLast(sectionLevel, following) {
				parent = "    "
			}
			branch, rail = parent+branch, parent+rail
		} else if len(following) > 0 && following[0].Level == subsectionLevel {
			rail += "│"
		}
		entries = append(entries, Entry{
			Branch: branch, Rail: strings.Repeat(rail+"\n", wrappedLines),
			Columns: len([]rune(branch)), ID: heading.ID, Text: heading.Text,
		})
	}
	return entries
}

func isLast(level int, following []markdown.Heading) bool {
	for _, heading := range following {
		if heading.Level < level {
			return true
		}
		if heading.Level == level {
			return false
		}
	}
	return true
}
