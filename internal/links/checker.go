package links

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
)

type Origin struct {
	File string
	Line int
}

type Page struct {
	Path    string
	File    string
	HTML    string
	Origins map[string]Origin
}

type Site struct {
	Pages []Page
	Files map[string]bool
}

var (
	referencePattern = regexp.MustCompile(`(?s) (?:href|src|action)="([^"]*)"`)
	idPattern        = regexp.MustCompile(` id="([^"]*)"`)
)

func Check(site Site) error {
	anchors := map[string]map[string]bool{}
	for _, page := range site.Pages {
		ids, err := collectIDs(page)
		if err != nil {
			return err
		}
		anchors[page.Path] = ids
	}
	var broken []error
	for _, page := range site.Pages {
		var seen []string
		for _, match := range referencePattern.FindAllStringSubmatch(page.HTML, -1) {
			target := html.UnescapeString(match[1])
			if slices.Contains(seen, target) {
				continue
			}
			seen = append(seen, target)
			if problem := resolve(site, anchors, page, target); problem != "" {
				broken = append(broken, page.failure(target, problem))
			}
		}
	}
	return errors.Join(broken...)
}

func collectIDs(page Page) (map[string]bool, error) {
	ids := map[string]bool{}
	for _, match := range idPattern.FindAllStringSubmatch(page.HTML, -1) {
		id := html.UnescapeString(match[1])
		if ids[id] {
			return nil, fmt.Errorf("%s: the id %q appears twice", page.name(), id)
		}
		ids[id] = true
	}
	return ids, nil
}

func resolve(site Site, anchors map[string]map[string]bool, page Page, target string) string {
	parsed, err := url.Parse(target)
	if err != nil {
		return "is not a valid address"
	}
	if parsed.Scheme != "" || parsed.Host != "" {
		return ""
	}
	destination := (&url.URL{Path: page.Path}).ResolveReference(parsed).Path
	ids, isPage := anchors[destination]
	switch {
	case !isPage && !site.Files[destination]:
		if _, exists := anchors[destination+"/"]; exists {
			return "is missing its final slash"
		}
		return "leads nowhere"
	case parsed.Fragment != "" && !ids[parsed.Fragment]:
		return "names an anchor that does not exist"
	default:
		return ""
	}
}

func (p Page) failure(target, problem string) error {
	if origin, known := p.Origins[target]; known {
		return fmt.Errorf("%s:%d: link %s %s", origin.File, origin.Line, target, problem)
	}
	return fmt.Errorf("%s: link %s %s", p.name(), target, problem)
}

func (p Page) name() string {
	if p.File != "" {
		return p.File
	}
	return p.Path
}
