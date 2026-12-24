package markdown

import (
	"fmt"

	"terbe.dev/site/internal/citation"
)

type Document struct {
	HTML       string
	Headings   []Heading
	Passages   []Passage
	References []CitedReference
	Links      []Link
	Words      int
	HasMath    bool
}

type Heading struct {
	Level int
	ID    string
	Text  string
}

type Passage struct {
	Anchor string
	Line   int
	Text   string
}

type CitedReference struct {
	citation.Reference
	Label     string
	Citations []string
}

type Link struct {
	Target string
	Line   int
}

type Error struct {
	File string
	Line int
	Err  error
}

func (e *Error) Error() string { return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Err) }
func (e *Error) Unwrap() error { return e.Err }
