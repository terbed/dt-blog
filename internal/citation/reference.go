package citation

import (
	"fmt"
	"slices"
	"strings"
)

type Author struct {
	Family string
	Given  string
}

func (a Author) String() string {
	var initials []string
	for _, name := range strings.Fields(a.Given) {
		initials = append(initials, string([]rune(name)[0])+".")
	}
	if len(initials) == 0 {
		return a.Family
	}
	return a.Family + ", " + strings.Join(initials, " ")
}

type Reference struct {
	Key       string
	Authors   []Author
	Title     string
	Journal   string
	Volume    string
	Number    string
	Pages     string
	Publisher string
	Year      string
	URL       string
}

func (r Reference) Byline() string {
	names := make([]string, len(r.Authors))
	for index, author := range r.Authors {
		names[index] = author.String()
	}
	return strings.Join(names, "; ")
}

func (r Reference) Imprint() string {
	journal := r.Journal
	if r.Volume != "" {
		journal += " " + r.Volume
	}
	if r.Number != "" {
		journal += "(" + r.Number + ")"
	}
	parts := []string{journal, pageRange(r.Pages), r.Publisher, r.Year}
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), ", ")
}

func pageRange(pages string) string {
	if pages == "" {
		return ""
	}
	return "pp. " + strings.ReplaceAll(strings.ReplaceAll(pages, "--", "-"), "-", "–")
}

type Bibliography struct {
	references map[string]Reference
	labels     map[string]string
}

func NewBibliography(references []Reference) (Bibliography, error) {
	bibliography := Bibliography{references: map[string]Reference{}, labels: map[string]string{}}
	sharing := map[string][]string{}
	for _, reference := range references {
		if _, taken := bibliography.references[reference.Key]; taken {
			return Bibliography{}, fmt.Errorf("reference %q is defined twice", reference.Key)
		}
		bibliography.references[reference.Key] = reference
		label := reference.Authors[0].Family + shortYear(reference.Year)
		label = strings.ReplaceAll(label, " ", "")
		sharing[label] = append(sharing[label], reference.Key)
	}
	for label, keys := range sharing {
		slices.Sort(keys)
		for index, key := range keys {
			bibliography.labels[key] = label
			if len(keys) > 1 {
				bibliography.labels[key] = label + string(rune('a'+index))
			}
		}
	}
	return bibliography, nil
}

func (b Bibliography) Find(key string) (reference Reference, label string, found bool) {
	reference, found = b.references[key]
	return reference, b.labels[key], found
}

func shortYear(year string) string {
	return year[max(0, len(year)-2):]
}
