package scaffold

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"terbe.dev/site/internal/blog"
)

type Output interface {
	Create(name string, data []byte) error
}

type Deps struct {
	Output Output
	Site   func() (blog.Site, error)
	Now    func() time.Time
}

type Scaffold struct {
	output Output
	site   func() (blog.Site, error)
	now    func() time.Time
}

func New(deps *Deps) *Scaffold {
	return &Scaffold{output: deps.Output, site: deps.Site, now: deps.Now}
}

func (s *Scaffold) File(section blog.Section, title string) (file string, err error) {
	slug := Slug(title)
	if slug == "" {
		return "", errors.New("the title needs at least one letter or digit")
	}
	return fmt.Sprintf("content/%s/%s.md", section.Folder(), slug), nil
}

func (s *Scaffold) Draft(section blog.Section, title string) (file string, err error) {
	if file, err = s.File(section, title); err != nil {
		return "", err
	}
	site, err := s.site()
	if err != nil {
		return "", err
	}
	extra := ""
	if section == blog.Projects {
		extra = "project:\n  status: active\n  # period: \"2026–\"\n  # role: Author\n  # repo: https://github.com/terbed/\n  # stack: [Go]\n"
	}
	text := fmt.Sprintf("---\ntitle: %s\ndate: %s\ntags: []\nsummary: %s one or two sentences for lists, the feed and search engines.\ndraft: true\n%s---\n\n",
		strconv.Quote(title), site.Today(s.now()), blog.SummaryPlaceholder, extra)
	return file, s.output.Create(file, []byte(text))
}

var plainLetters = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ö", "o", "ő", "o", "ú", "u", "ü", "u", "ű", "u", "'", "", "’", "",
)

func Slug(title string) string {
	words := strings.FieldsFunc(plainLetters.Replace(strings.ToLower(title)), func(character rune) bool {
		return character > unicode.MaxASCII || !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
	return strings.Join(words, "-")
}
