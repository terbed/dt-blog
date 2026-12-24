package cv

import "slices"

const PDFPath = "/cv/daniel-terbe-cv.pdf"

type CV struct {
	Name         string
	Headline     string
	Email        string
	Links        []Link
	Experience   []Position
	Education    []Degree
	Publications []Publication
	Talks        []Talk
	Skills       []SkillGroup
}

type Link struct {
	Label string
	URL   string
}

func (c CV) ReplacingLinks(urls []string, replacement ...Link) CV {
	links := c.Links
	c.Links = nil
	for _, link := range links {
		if slices.Contains(urls, link.URL) {
			c.Links = append(c.Links, replacement...)
			continue
		}
		c.Links = append(c.Links, link)
	}
	return c
}

type Position struct {
	Role         string
	Organization string
	Abbreviation string
	Unit         string
	Location     string
	URL          string
	Period       Period
	Summary      Text
}

type Degree struct {
	Title       string
	Institution string
	Location    string
	Period      Period
	Details     []Detail
}

type Detail struct {
	Label string
	Text  Text
}

type Publication struct {
	Title   string
	Authors []string
	Date    Month
	Journal string
	Volume  string
	Issue   string
	Pages   string
	DOI     string
}

type Talk struct {
	Title    string
	Authors  []string
	Date     Month
	Event    string
	Location string
	Dates    string
	Pages    string
	DOI      string
	Link     Link
}

type SkillGroup struct {
	Name  string
	Items []string
}

type Text []Span

type Span struct {
	Text   string
	Strong bool
	URL    string
}

func (t Text) String() string {
	var plain string
	for _, span := range t {
		plain += span.Text
	}
	return plain
}
