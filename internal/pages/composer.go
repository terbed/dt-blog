package pages

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"strconv"
	"strings"

	"terbe.dev/site/internal/blog"
)

type Assets interface {
	URL(name string) (string, error)
}

type ComposerConfig struct {
	Site    blog.Site
	Preview bool
}

type ComposerDeps struct {
	Templates fs.FS
	Assets    Assets
}

type Composer struct {
	site      blog.Site
	preview   bool
	templates map[string]*template.Template
}

const (
	homeTemplate     = "home.html"
	sectionTemplate  = "section.html"
	postTemplate     = "post.html"
	tagsTemplate     = "tags.html"
	tagTemplate      = "tag.html"
	aboutTemplate    = "about.html"
	cvTemplate       = "cv.html"
	searchTemplate   = "search.html"
	notFoundTemplate = "404.html"
)

func NewComposer(cfg *ComposerConfig, deps *ComposerDeps) (*Composer, error) {
	base := template.New("").Funcs(template.FuncMap{
		"asset":     deps.Assets.URL,
		"thousands": thousands,
		"trusted":   func(markup string) template.HTML { return template.HTML(markup) },
		"join":      strings.Join,
		"bare":      bareAddress,
	})
	base, err := base.ParseFS(deps.Templates, "base.html", "partials.html")
	if err != nil {
		return nil, err
	}
	composer := &Composer{site: cfg.Site, preview: cfg.Preview, templates: map[string]*template.Template{}}
	for _, name := range []string{
		homeTemplate, sectionTemplate, postTemplate, tagsTemplate, tagTemplate,
		aboutTemplate, cvTemplate, searchTemplate, notFoundTemplate,
	} {
		page, err := base.Clone()
		if err != nil {
			return nil, err
		}
		if composer.templates[name], err = page.ParseFS(deps.Templates, name); err != nil {
			return nil, err
		}
	}
	return composer, nil
}

var addressScheme = strings.NewReplacer("https://www.", "", "https://", "")

func bareAddress(url string) template.HTML {
	address := template.HTMLEscapeString(addressScheme.Replace(url))
	return template.HTML(strings.ReplaceAll(address, "/", "/<wbr>"))
}

type NavItem struct {
	Label   string
	Name    string
	Path    string
	Current bool
}

type frame struct {
	Site        blog.Site
	Preview     bool
	Title       string
	Description string
	Path        string
	Article     bool
	Indexed     bool
	HasMath     bool
	Source      string
	Metadata    map[string]any
	Nav         []NavItem
	Buffer      Buffer
	Body        any
}

type Buffer struct {
	File     string
	Modified bool
	Measure  string
}

func (f frame) SearchIndex() string { return SearchIndexPath }
func (f frame) Palette() string     { return PalettePath }

func (f frame) Canonical() string { return f.Site.URL(f.Path) }

func (f frame) HeadTitle() string {
	if f.Title == "" {
		return f.Site.Title + " – " + f.Site.Author
	}
	return f.Title + " – " + f.Site.Title
}

func (c *Composer) compose(name string, page frame) ([]byte, error) {
	page.Site, page.Preview = c.site, c.preview
	page.Nav = navigation(page.Path)
	if page.Description == "" {
		page.Description = c.site.Description
	}
	var out bytes.Buffer
	if err := c.templates[name].ExecuteTemplate(&out, "base", page); err != nil {
		return nil, fmt.Errorf("templates/%s: %w", name, err)
	}
	return out.Bytes(), nil
}

func navigation(current string) []NavItem {
	items := []NavItem{
		{Label: "writing", Path: "/writing/"},
		{Label: "projects", Path: "/projects/"},
		{Label: "about", Path: "/about/"},
		{Label: "cv", Path: "/cv/"},
		{Label: "grep", Name: "grep (search)", Path: "/search/"},
	}
	for index, item := range items {
		items[index].Current = strings.HasPrefix(current, item.Path)
	}
	return items
}

func thousands(number int) string {
	digits := strconv.Itoa(number)
	if len(digits) <= 3 {
		return digits
	}
	return thousands(number/1000) + "," + digits[len(digits)-3:]
}
