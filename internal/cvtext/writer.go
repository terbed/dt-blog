package cvtext

import (
	"strings"
	"unicode/utf8"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/timeline"
)

type WriterConfig struct {
	Columns int
}

type Writer struct {
	columns int
}

func NewWriter(cfg *WriterConfig) *Writer {
	return &Writer{columns: cfg.Columns}
}

const indent = "    "

func (w *Writer) Write(resume cv.CV) string {
	var page sheet
	page.line(resume.Name)
	page.line(resume.Headline)
	page.line("")
	page.line(resume.Email)
	for _, link := range resume.Links {
		page.line(link.Label)
	}

	w.timeline(&page, "EXPERIENCE", timeline.Experience(resume.Experience))
	w.timeline(&page, "EDUCATION", timeline.Education(resume.Education))
	page.section("SKILLS")
	w.skills(&page, resume.Skills)
	page.section("PUBLICATIONS")
	for _, paper := range resume.Publications {
		w.work(&page, paper.Date, paper.Title, paper.Byline(), paper.Venue(), paper.Link().Label)
	}
	page.section("CONFERENCES")
	for _, talk := range resume.Talks {
		w.work(&page, talk.Date, talk.Title, talk.Byline(), talk.Venue(), talk.Source().Label)
	}
	return strings.TrimRight(strings.Join(page.lines, "\n"), "\n") + "\n"
}

type sheet struct{ lines []string }

func (s *sheet) line(text string) {
	s.lines = append(s.lines, strings.ReplaceAll(strings.TrimRight(text, " "), cv.NoBreakSpace, " "))
}

func (s *sheet) section(title string) {
	for len(s.lines) > 0 && s.lines[len(s.lines)-1] == "" {
		s.lines = s.lines[:len(s.lines)-1]
	}
	s.line("")
	s.line("")
	s.line(title)
	s.line("")
}

func (s *sheet) block(prefix, continuation, text string, columns int) {
	for index, line := range Wrap(text, columns-utf8.RuneCountInString(prefix)) {
		if index > 0 {
			prefix = continuation
		}
		s.line(prefix + line)
	}
}

func (w *Writer) timeline(page *sheet, title string, entries []timeline.Entry) {
	if len(entries) == 0 {
		return
	}
	page.section(title)
	last := len(entries) - 1
	for _, entry := range entries[:last] {
		w.entry(page, entry, "│  ")
		page.line("│")
	}
	w.entry(page, entries[last], "   ")
}

func (w *Writer) entry(page *sheet, entry timeline.Entry, rail string) {
	page.block("●  ", rail, entry.Title, w.columns)
	place := entry.Place()
	if entry.Location != "" {
		place += ", " + entry.Location
	}
	page.block(rail, rail, place, w.columns)
	page.line(rail + entry.Period.String())
	page.line(rail)
	for _, detail := range entry.Details {
		text := detail.Text.String()
		if detail.Label != "" {
			text = detail.Label + ": " + text
		}
		page.block(rail, rail, text, w.columns)
	}
}

func (w *Writer) skills(page *sheet, groups []cv.SkillGroup) {
	widest := 0
	for _, group := range groups {
		widest = max(widest, utf8.RuneCountInString(group.Name))
	}
	for _, group := range groups {
		label := indent + group.Name + ":" + strings.Repeat(" ", widest-utf8.RuneCountInString(group.Name)+2)
		page.block(label, strings.Repeat(" ", utf8.RuneCountInString(label)), strings.Join(group.Items, ", "), w.columns)
	}
}

func (w *Writer) work(page *sheet, date cv.Month, title, byline, venue, source string) {
	hang := strings.Repeat(" ", len("2006-01")+2)
	page.block(date.String()+"  ", hang, title, w.columns)
	page.block(hang, hang, byline, w.columns)
	page.block(hang, hang, venue, w.columns)
	page.line(hang + source)
	page.line("")
}

func Wrap(text string, columns int) []string {
	var lines []string
	line := ""
	for _, word := range strings.Split(text, " ") {
		switch {
		case line == "":
			line = word
		case utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) <= columns:
			line += " " + word
		default:
			lines = append(lines, line)
			line = word
		}
	}
	return append(lines, line)
}
