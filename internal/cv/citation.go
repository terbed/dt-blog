package cv

import "strings"

const NoBreakSpace = "\u00a0"

func (p Publication) Byline() string { return byline(p.Authors) }
func (t Talk) Byline() string        { return byline(t.Authors) }

func byline(authors []string) string {
	return strings.ReplaceAll(strings.ReplaceAll(strings.Join(authors, ", "), " ", NoBreakSpace), ","+NoBreakSpace, ", ")
}

func (p Publication) Venue() string {
	venue := p.Journal + " " + p.Volume
	if p.Issue != "" {
		venue += "(" + p.Issue + ")"
	}
	return venue + ", " + p.Pages
}

func (p Publication) Link() Link { return doiLink(p.DOI) }

func (t Talk) Venue() string {
	parts := []string{t.Event, t.Location}
	if t.Dates != "" {
		parts = append(parts, t.Dates)
	}
	if t.Pages != "" {
		parts = append(parts, "pp."+NoBreakSpace+t.Pages)
	}
	return strings.Join(parts, ", ")
}

func (t Talk) Source() Link {
	if t.DOI != "" {
		return doiLink(t.DOI)
	}
	return Link{Label: strings.TrimSuffix(strings.TrimPrefix(t.Link.Label, "https://"), "/"), URL: t.Link.URL}
}

func doiLink(doi string) Link {
	return Link{Label: "doi:" + doi, URL: "https://doi.org/" + doi}
}
