package blog

import (
	"fmt"
	"strings"
)

type Section int

const (
	Writing Section = iota
	Projects
)

func (s Section) Name() string {
	switch s {
	case Writing:
		return "writing"
	case Projects:
		return "projects"
	}
	panic(fmt.Sprintf("unknown section %d", int(s)))
}

func (s Section) Folder() string {
	switch s {
	case Writing:
		return "posts"
	case Projects:
		return "projects"
	}
	panic(fmt.Sprintf("unknown section %d", int(s)))
}

func (s Section) Path() string { return "/" + s.Name() + "/" }

const SummaryPlaceholder = "TODO"

type OutlineRule int

const (
	OutlineWhenLong OutlineRule = iota
	OutlineAlways
	OutlineNever
)

const longPostSections = 3

func (r OutlineRule) ShownFor(sections int) bool {
	switch r {
	case OutlineWhenLong:
		return sections >= longPostSections
	case OutlineAlways:
		return sections > 0
	case OutlineNever:
		return false
	}
	panic(fmt.Sprintf("unknown outline rule %d", int(r)))
}

type Status string

const (
	Active   Status = "active"
	Shipped  Status = "shipped"
	Archived Status = "archived"
)

func ParseStatus(text string) (Status, error) {
	switch status := Status(text); status {
	case Active, Shipped, Archived:
		return status, nil
	default:
		return "", fmt.Errorf("status %q is not active, shipped or archived", text)
	}
}

type Project struct {
	Period     string
	Status     Status
	Repository string
	Role       string
	Stack      []string
}

type Post struct {
	Section     Section
	Slug        string
	Title       string
	Published   Date
	Updated     Date
	Tags        []string
	Summary     string
	Draft       bool
	OutlineRule OutlineRule
	Aliases     []string
	Project     *Project
	Source      Source
}

type Source struct {
	File      string
	Markdown  string
	FirstLine int
	Published string
	Notation  Notation
}

type Notation string

const (
	LaTeX Notation = "latex"
	Typst Notation = "typst"
)

func ParseNotation(text string) (Notation, error) {
	switch notation := Notation(text); notation {
	case LaTeX, Typst:
		return notation, nil
	default:
		return "", fmt.Errorf("maths is written in latex or typst, not %q", text)
	}
}

func (p Post) Path() string       { return p.Section.Path() + p.Slug + "/" }
func (p Post) SourcePath() string { return p.Section.Path() + p.Slug + ".md" }

func (p Post) VisibleOn(today Date) bool {
	return !p.Draft && !p.Published.After(today)
}

func (p Post) DiscussionTerm() string {
	if len(p.Aliases) > 0 {
		return strings.TrimPrefix(p.Aliases[0], "/")
	}
	return strings.Trim(p.Path(), "/")
}
