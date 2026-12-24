package feed

import (
	"encoding/xml"
	"html"
	"net/url"
	"regexp"
	"time"

	"terbe.dev/site/internal/blog"
)

const declaration = xml.Header + `<?xml-stylesheet type="text/css" href="`

type Item struct {
	Post blog.Post
	HTML string
}

type document struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Content string   `xml:"xmlns:content,attr"`
	Atom    string   `xml:"xmlns:atom,attr"`
	Creator string   `xml:"xmlns:dc,attr"`
	Channel channel  `xml:"channel"`
}

type channel struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Language    string `xml:"language"`
	Self        self   `xml:"atom:link"`
	Items       []item `xml:"item"`
}

type self struct {
	URL  string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type item struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	ID          string   `xml:"guid"`
	Published   string   `xml:"pubDate"`
	Creator     string   `xml:"dc:creator"`
	Rights      string   `xml:"dc:rights"`
	Categories  []string `xml:"category"`
	Description string   `xml:"description"`
	Content     string   `xml:"content:encoded"`
}

func Write(site blog.Site, stylesheet string, items []Item) ([]byte, error) {
	feed := document{
		Version: "2.0", Content: "http://purl.org/rss/1.0/modules/content/", Atom: "http://www.w3.org/2005/Atom",
		Creator: "http://purl.org/dc/elements/1.1/",
		Channel: channel{
			Title: site.FeedTitle, Link: site.URL("/"), Description: site.Description, Language: site.Language,
			Self: self{URL: site.URL("/feed.xml"), Rel: "self", Type: "application/rss+xml"},
		},
	}
	for _, entry := range items {
		address := site.URL(entry.Post.Path())
		page, err := url.Parse(address)
		if err != nil {
			return nil, err
		}
		feed.Channel.Items = append(feed.Channel.Items, item{
			Title: entry.Post.Title, Link: address, ID: address, Creator: site.Author,
			Rights:    "© " + site.Author + ", " + site.Licence.Name + ", " + site.Licence.URL,
			Published: entry.Post.Published.MidnightUTC().Format(time.RFC1123Z), Categories: entry.Post.Tags,
			Description: entry.Post.Summary, Content: absolute(page, entry.HTML),
		})
	}
	body, err := xml.MarshalIndent(feed, "", " ")
	if err != nil {
		return nil, err
	}
	return append([]byte(declaration+stylesheet+"\"?>\n"), append(body, '\n')...), nil
}

var linkPattern = regexp.MustCompile(`( (?:href|src)=")([^"]*)"`)

func absolute(page *url.URL, markup string) string {
	return linkPattern.ReplaceAllStringFunc(markup, func(attribute string) string {
		match := linkPattern.FindStringSubmatch(attribute)
		target, err := url.Parse(html.UnescapeString(match[2]))
		if err != nil || target.IsAbs() {
			return attribute
		}
		return match[1] + html.EscapeString(page.ResolveReference(target).String()) + `"`
	})
}
