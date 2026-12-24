package feed_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/feed"
)

func TestFeedCarriesWholePostsWithAbsoluteLinks(t *testing.T) {
	published, err := blog.ParseDate("2024-10-20")
	if err != nil {
		t.Fatal(err)
	}
	site := blog.Site{BaseURL: "https://terbe.dev", FeedTitle: "dt", Author: "Dániel Terbe", Language: "en-US", Licence: blog.Licence{Name: "CC BY 4.0", URL: "https://example.com/by/"}}
	post := blog.Post{Slug: "ema", Title: "EMA & friends", Published: published, Tags: []string{"quant"}}
	data, err := feed.Write(site, "/assets/feed.css", []feed.Item{{Post: post, HTML: `<a href="/cv/">cv</a> <a href="#fn:1">1</a> <img src="/media/a.png"> <a href="../b/?x=1&amp;y=2">b</a> <a href="mailto:a@b.c">`}})
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Item struct {
			Title  string `xml:"title"`
			GUID   string `xml:"guid"`
			Date   string `xml:"pubDate"`
			Rights string `xml:"rights"`
			Body   string `xml:"encoded"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Item.Title != "EMA & friends" || parsed.Item.GUID != "https://terbe.dev/writing/ema/" || parsed.Item.Date != "Sun, 20 Oct 2024 00:00:00 +0000" {
		t.Errorf("got %+v", parsed.Item)
	}
	if parsed.Item.Rights != "© Dániel Terbe, CC BY 4.0, https://example.com/by/" {
		t.Errorf("got %s", parsed.Item.Rights)
	}
	want := `<a href="https://terbe.dev/cv/">cv</a> <a href="https://terbe.dev/writing/ema/#fn:1">1</a> <img src="https://terbe.dev/media/a.png"> <a href="https://terbe.dev/writing/b/?x=1&amp;y=2">b</a> <a href="mailto:a@b.c">`
	if parsed.Item.Body != want {
		t.Errorf("got %s", parsed.Item.Body)
	}
	if !strings.Contains(string(data), `<?xml-stylesheet type="text/css" href="/assets/feed.css"?>`) {
		t.Error("browsers get no stylesheet")
	}
}
