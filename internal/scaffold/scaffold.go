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
	Now    func() time.Time
}

type Scaffold struct {
	output Output
	now    func() time.Time
}

func New(deps *Deps) *Scaffold {
	return &Scaffold{output: deps.Output, now: deps.Now}
}

func (s *Scaffold) Draft(section blog.Section, title string) (file string, err error) {
	slug := Slug(title)
	if slug == "" {
		return "", errors.New("the title needs at least one letter or digit")
	}
	folder, extra := "posts", ""
	if section == blog.Projects {
		folder, extra = "projects", "project:\n  status: active\n  # period: \"2026–\"\n  # role: Author\n  # repo: https://github.com/terbed/\n  # stack: [Go]\n"
	}
	file = fmt.Sprintf("content/%s/%s.md", folder, slug)
	text := fmt.Sprintf("---\ntitle: %s\ndate: %s\ntags: []\nsummary: TODO one or two sentences for lists, the feed and search engines.\ndraft: true\n%s---\n\n",
		strconv.Quote(title), blog.DateOf(s.now()), extra)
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
