package palette_test

import (
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/palette"
)

func TestThePaletteListsTheCVThenPostsThenProjectsThenTags(t *testing.T) {
	data, err := palette.Write(palette.Entries(blog.Library{Posts: []blog.Post{
		{Section: blog.Projects, Slug: "tool", Title: "Tool"},
		{Section: blog.Writing, Slug: "ema", Title: "EMA", Tags: []string{"quant"}},
	}}))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"kind":"page","label":"cv.pdf","path":"/cv/daniel-terbe-cv.pdf"},` +
		`{"kind":"writing","label":"EMA","path":"/writing/ema/"},` +
		`{"kind":"project","label":"Tool","path":"/projects/tool/"},` +
		`{"kind":"tag","label":"#quant","path":"/tags/quant/"}]`
	if string(data) != want {
		t.Errorf("got %s", data)
	}
}
