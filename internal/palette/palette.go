package palette

import (
	"encoding/json"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/cv"
)

type Kind string

const (
	Page    Kind = "page"
	Writing Kind = "writing"
	Project Kind = "project"
	Tag     Kind = "tag"
)

type Entry struct {
	Kind  Kind   `json:"kind"`
	Label string `json:"label"`
	Path  string `json:"path"`
}

func Entries(library blog.Library) []Entry {
	entries := []Entry{{Kind: Page, Label: "cv.pdf", Path: cv.PDFPath}}
	for _, post := range library.In(blog.Writing) {
		entries = append(entries, Entry{Kind: Writing, Label: post.Title, Path: post.Path()})
	}
	for _, post := range library.In(blog.Projects) {
		entries = append(entries, Entry{Kind: Project, Label: post.Title, Path: post.Path()})
	}
	for _, tag := range library.Tags() {
		entries = append(entries, Entry{Kind: Tag, Label: "#" + tag.Name, Path: tag.Path()})
	}
	return entries
}

func Write(entries []Entry) ([]byte, error) { return json.Marshal(entries) }
