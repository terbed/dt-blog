package links_test

import (
	"testing"

	"terbe.dev/site/internal/links"
)

func check(html string) error {
	return links.Check(links.Site{
		Pages: []links.Page{
			{Path: "/a/", HTML: html, Origins: map[string]links.Origin{"/gone/": {File: "posts/a.md", Line: 7}}},
			{Path: "/b/", HTML: `<h2 id="part">`},
		},
		Files: map[string]bool{"/feed.xml": true},
	})
}

func assertFails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Errorf("got error %v, want %s", err, want)
	}
}

func TestWorkingLinksPass(t *testing.T) {
	if err := check(`<a id="here" href="/b/#part"> <a href="#here"> <a href="/feed.xml"> <a href="https://example.com/x"> <a href="mailto:a@b.c"> <a href="../b/"> <a href="../b/#part"> <a href="../feed.xml">`); err != nil {
		t.Error(err)
	}
}

func TestBrokenLinks(t *testing.T) {
	t.Run("name the line that wrote them", func(t *testing.T) {
		assertFails(t, check(`<a href="/gone/">`), "posts/a.md:7: link /gone/ leads nowhere")
	})
	t.Run("name the page when a template wrote them", func(t *testing.T) {
		assertFails(t, check(`<img src="/lost.png">`), "/a/: link /lost.png leads nowhere")
	})
	t.Run("name the file of the page when the line is unknown", func(t *testing.T) {
		err := links.Check(links.Site{Pages: []links.Page{{Path: "/a/", File: "posts/a.md", HTML: `<img src="/lost.png">`}}})
		assertFails(t, err, "posts/a.md: link /lost.png leads nowhere")
	})
	t.Run("are resolved from the page that has them", func(t *testing.T) {
		assertFails(t, check(`<a href="../gone/">`), "/a/: link ../gone/ leads nowhere")
	})
	t.Run("include anchors", func(t *testing.T) {
		assertFails(t, check(`<a href="/b/#other">`), "/a/: link /b/#other names an anchor that does not exist")
	})
	t.Run("include pages that would redirect", func(t *testing.T) {
		assertFails(t, check(`<a href="/b">`), "/a/: link /b is missing its final slash")
	})
}

func TestIDsAreUniqueOnAPage(t *testing.T) {
	assertFails(t, check(`<p id="x"><p id="x">`), `/a/: the id "x" appears twice`)
}
