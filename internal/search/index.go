package search

import (
	"encoding/json"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/markdown"
)

type Entry struct {
	File  string    `json:"file"`
	Path  string    `json:"path"`
	Title string    `json:"title"`
	Lines []Passage `json:"lines"`
}

type Passage struct {
	Number int    `json:"n"`
	Anchor string `json:"id,omitempty"`
	Text   string `json:"text"`
}

func NewEntry(post blog.Post, document markdown.Document) Entry {
	entry := Entry{File: post.SourcePath()[1:], Path: post.Path(), Title: post.Title}
	entry.Lines = append(entry.Lines, Passage{Number: 1, Text: post.Summary})
	for _, tag := range post.Tags {
		entry.Lines = append(entry.Lines, Passage{Number: 1, Text: "#" + tag})
	}
	for _, passage := range document.Passages {
		entry.Lines = append(entry.Lines, Passage{Number: passage.Line, Anchor: passage.Anchor, Text: passage.Text})
	}
	return entry
}

func Write(entries []Entry) ([]byte, error) { return json.Marshal(entries) }
