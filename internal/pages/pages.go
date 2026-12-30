package pages

import (
	"fmt"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/outline"
	"terbe.dev/site/internal/timeline"
)

const (
	SearchIndexPath = "/search/index.json"
	PalettePath     = "/palette.json"
	wordsPerMinute  = 200
)

type Listed struct {
	blog.Post
	Words int
}

func (l Listed) Minutes() int { return max(1, (l.Words+wordsPerMinute/2)/wordsPerMinute) }

type Home struct {
	Tags     []blog.Tag
	Writing  []Listed
	Projects []Listed
}

func (c *Composer) Home(home Home) ([]byte, error) {
	return c.compose(homeTemplate, frame{Path: "/", Indexed: true, Buffer: Buffer{File: "dt.7"}, Body: home})
}

type Section struct {
	Section blog.Section
	Posts   []Listed
	Tags    []blog.Tag
}

func (s Section) Words() int {
	words := 0
	for _, post := range s.Posts {
		words += post.Words
	}
	return words
}

func (c *Composer) Section(section Section) ([]byte, error) {
	name := section.Section.Name()
	return c.compose(sectionTemplate, frame{
		Title: name, Path: section.Section.Path(), Indexed: true,
		Buffer: Buffer{File: name + "/", Measure: count(len(section.Posts), "file")}, Body: section,
	})
}

type Post struct {
	Listed
	Document markdown.Document
	Newer    *blog.Post
	Older    *blog.Post
}

func (p Post) InvitesSubscribers(newsletter blog.Newsletter) bool {
	return newsletter.Configured() && p.Section == blog.Writing
}

func (p Post) Outline() []outline.Entry {
	if !p.OutlineRule.ShownFor(outline.Sections(p.Document.Headings)) {
		return nil
	}
	return outline.Tree(p.Document.Headings)
}

func (c *Composer) Post(post Post) ([]byte, error) {
	return c.compose(postTemplate, frame{
		Title: post.Title, Description: post.Summary, Path: post.Path(), Article: true, Indexed: true, Source: post.SourcePath(),
		HasMath: post.Document.HasMath, Metadata: c.blogPosting(post.Listed.Post),
		Buffer: Buffer{File: post.SourcePath()[1:], Modified: post.Draft, Measure: thousands(post.Words) + " words"}, Body: post,
	})
}

func (c *Composer) blogPosting(post blog.Post) map[string]any {
	modified := post.Published
	if !post.Updated.IsZero() {
		modified = post.Updated
	}
	return map[string]any{
		"@context": "https://schema.org", "@type": "BlogPosting",
		"headline": post.Title, "description": post.Summary, "keywords": post.Tags,
		"datePublished": post.Published.String(), "dateModified": modified.String(),
		"url": c.site.URL(post.Path()), "inLanguage": c.site.Language, "license": c.site.Licence.URL,
		"author": map[string]any{"@type": "Person", "name": c.site.Author, "url": c.site.URL("/about/")},
	}
}

func (c *Composer) Tags(tags []blog.Tag) ([]byte, error) {
	return c.compose(tagsTemplate, frame{Title: "tags", Path: "/tags/", Indexed: true, Buffer: Buffer{File: "tags/", Measure: count(len(tags), "tag")}, Body: tags})
}

type Tag struct {
	Name  string
	Posts []Listed
}

func (c *Composer) Tag(tag Tag) ([]byte, error) {
	return c.compose(tagTemplate, frame{
		Title: "#" + tag.Name, Path: blog.TagPath(tag.Name), Indexed: true, Description: "Everything tagged #" + tag.Name + ".",
		Buffer: Buffer{File: "tags/" + tag.Name, Measure: count(len(tag.Posts), "file")}, Body: tag,
	})
}

type About struct {
	Page     blog.Page
	Document markdown.Document
	CV       string
}

func (c *Composer) About(about About) ([]byte, error) {
	return c.compose(aboutTemplate, frame{
		Title: about.Page.Title, Description: about.Page.Summary, Path: "/about/", Indexed: true, HasMath: about.Document.HasMath,
		Buffer: Buffer{File: "about.md", Measure: thousands(about.Document.Words) + " words"}, Body: about,
	})
}

type CV struct {
	cv.CV
	Experience []timeline.Entry
	Education  []timeline.Entry
	PDF        string
	Text       string
}

func (c *Composer) CV(resume CV) ([]byte, error) {
	return c.compose(cvTemplate, frame{
		Title: "CV", Description: resume.Name + ", " + resume.Headline + ". Experience, education, publications and skills.",
		Path: "/cv/", Indexed: true, Buffer: Buffer{File: "cv.yaml", Measure: count(len(resume.Experience)+len(resume.Education), "commit")}, Body: resume,
	})
}

type Search struct {
	Posts []Listed
	Tags  []blog.Tag
}

func (c *Composer) Search(search Search) ([]byte, error) {
	return c.compose(searchTemplate, frame{Title: "grep", Description: "Search everything on this site.", Path: "/search/", Indexed: true, Buffer: Buffer{File: "*scratch*", Measure: count(len(search.Posts), "file")}, Body: search})
}

func (c *Composer) NotFound() ([]byte, error) {
	return c.compose(notFoundTemplate, frame{Title: "No such file or directory", Path: "/404.html", Buffer: Buffer{File: "[no name]", Measure: "exit 1"}})
}

func count(number int, noun string) string {
	if number == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", number, noun)
}
