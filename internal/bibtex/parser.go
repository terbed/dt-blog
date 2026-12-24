package bibtex

import (
	"fmt"
	"strings"
	"unicode"

	"terbe.dev/site/internal/citation"
)

func Parse(file, source string) ([]citation.Reference, error) {
	parser := &parser{file: file, source: source}
	var references []citation.Reference
	for parser.skipTo('@') {
		reference, err := parser.entry()
		if err != nil {
			return nil, err
		}
		references = append(references, reference)
	}
	return references, nil
}

type parser struct {
	file     string
	source   string
	position int
}

func (p *parser) entry() (citation.Reference, error) {
	start := p.position
	p.position++
	p.word()
	if !p.take('{') {
		return citation.Reference{}, p.failure("expected { after the entry type")
	}
	key := p.word()
	if key == "" {
		return citation.Reference{}, p.failure("the entry has no key")
	}
	fields := map[string]string{}
	for p.take(',') {
		name := strings.ToLower(p.word())
		if name == "" {
			break
		}
		if !p.take('=') {
			return citation.Reference{}, p.failure("expected = after " + name)
		}
		value, err := p.value()
		if err != nil {
			return citation.Reference{}, err
		}
		fields[name] = value
	}
	if !p.take('}') {
		return citation.Reference{}, p.failure("expected , or } in entry " + key)
	}
	if fields["author"] == "" || fields["title"] == "" || fields["year"] == "" {
		p.position = start
		return citation.Reference{}, p.failure("entry " + key + " needs an author, a title and a year")
	}
	return citation.Reference{
		Key: key, Authors: authors(fields["author"]), Title: fields["title"], Journal: fields["journal"],
		Volume: fields["volume"], Number: fields["number"], Pages: fields["pages"],
		Publisher: fields["publisher"], Year: fields["year"], URL: fields["url"],
	}, nil
}

func (p *parser) value() (string, error) {
	p.space()
	if p.position >= len(p.source) {
		return "", p.failure("the file ends inside an entry")
	}
	switch p.source[p.position] {
	case '{':
		return p.delimited('}')
	case '"':
		return p.delimited('"')
	default:
		return p.word(), nil
	}
}

func (p *parser) delimited(closing byte) (string, error) {
	start := p.position
	depth := 0
	for index := start + 1; index < len(p.source); index++ {
		character := p.source[index]
		switch {
		case character == closing && depth == 0:
			p.position = index + 1
			text := strings.NewReplacer("{", "", "}", "").Replace(p.source[start+1 : index])
			return strings.Join(strings.Fields(text), " "), nil
		case character == '{':
			depth++
		case character == '}':
			depth--
		}
	}
	return "", p.failure("the value never closes")
}

func (p *parser) word() string {
	p.space()
	start := p.position
	for p.position < len(p.source) && !strings.ContainsRune("{}=,\"", rune(p.source[p.position])) && !unicode.IsSpace(rune(p.source[p.position])) {
		p.position++
	}
	return p.source[start:p.position]
}

func (p *parser) take(expected byte) bool {
	p.space()
	if p.position >= len(p.source) || p.source[p.position] != expected {
		return false
	}
	p.position++
	return true
}

func (p *parser) space() {
	for p.position < len(p.source) && unicode.IsSpace(rune(p.source[p.position])) {
		p.position++
	}
}

func (p *parser) skipTo(character byte) bool {
	offset := strings.IndexByte(p.source[p.position:], character)
	if offset < 0 {
		return false
	}
	p.position += offset
	return true
}

func (p *parser) failure(message string) error {
	line := 1 + strings.Count(p.source[:p.position], "\n")
	return fmt.Errorf("%s:%d: %s", p.file, line, message)
}

func authors(field string) []citation.Author {
	var authors []citation.Author
	for _, name := range strings.Split(field, " and ") {
		if family, given, inverted := strings.Cut(name, ","); inverted {
			authors = append(authors, citation.Author{Family: strings.TrimSpace(family), Given: strings.TrimSpace(given)})
			continue
		}
		words := strings.Fields(name)
		last := len(words) - 1
		authors = append(authors, citation.Author{Family: words[last], Given: strings.Join(words[:last], " ")})
	}
	return authors
}
