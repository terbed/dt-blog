package search_test

import (
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/search"
)

func TestEntriesPointIntoTheSourceFile(t *testing.T) {
	post := blog.Post{Slug: "ema", Title: "EMA", Summary: "Averages.", Tags: []string{"quant"}}
	document := markdown.Document{Passages: []markdown.Passage{{Anchor: "span", Line: 42, Text: "The span."}}}
	data, err := search.Write([]search.Entry{search.NewEntry(post, document)})
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"file":"writing/ema.md","path":"/writing/ema/","title":"EMA","lines":[{"n":1,"text":"Averages."},{"n":1,"text":"#quant"},{"n":42,"id":"span","text":"The span."}]}]`
	if string(data) != want {
		t.Errorf("got %s", data)
	}
}
