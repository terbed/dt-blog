package content

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"terbe.dev/site/internal/bibtex"
	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/citation"
	"terbe.dev/site/internal/cv"
)

const Folder = "content"

type Content struct {
	Site         blog.Site
	Library      blog.Library
	CV           cv.CV
	Bibliography citation.Bibliography
}

type LoaderDeps struct {
	Files fs.FS
}

type Loader struct {
	files fs.FS
}

func NewLoader(deps *LoaderDeps) *Loader {
	return &Loader{files: deps.Files}
}

func (l *Loader) Load() (Content, error) {
	site, siteErr := l.Site()
	resume, cvErr := load(l.files, "cv.yaml", parseCV)
	bibliography, bibErr := load(l.files, "references.bib", parseBibliography)
	about, aboutErr := load(l.files, "pages/about.md", func(file string, data []byte) (blog.Page, error) {
		return parsePage(file, string(data))
	})
	writing, writingErr := l.posts(blog.Writing)
	projects, projectsErr := l.posts(blog.Projects)
	if err := errors.Join(siteErr, cvErr, bibErr, aboutErr, writingErr, projectsErr); err != nil {
		return Content{}, err
	}
	library := blog.Library{Posts: append(writing, projects...), About: about}
	if err := keepToTheSet(site.Tags, library.Posts); err != nil {
		return Content{}, err
	}
	return Content{Site: site, Library: library, CV: resume, Bibliography: bibliography}, nil
}

func keepToTheSet(tags []string, posts []blog.Post) error {
	if len(tags) == 0 {
		return nil
	}
	var problems []error
	for _, post := range posts {
		for _, tag := range post.Tags {
			if !slices.Contains(tags, tag) {
				problems = append(problems, fmt.Errorf("%s:1: tag %q is not in the set that %s/site.yaml lists: %s", post.Source.File, tag, Folder, strings.Join(tags, ", ")))
			}
		}
	}
	return errors.Join(problems...)
}

func (l *Loader) Site() (blog.Site, error) { return load(l.files, "site.yaml", parseSite) }

func (l *Loader) posts(section blog.Section) ([]blog.Post, error) {
	files, err := fs.Glob(l.files, section.Folder()+"/*.md")
	if err != nil {
		return nil, err
	}
	var posts []blog.Post
	var problems []error
	for _, file := range files {
		post, err := load(l.files, file, func(file string, data []byte) (blog.Post, error) {
			return parsePost(file, section, string(data))
		})
		posts, problems = append(posts, post), append(problems, err)
	}
	return posts, errors.Join(problems...)
}

func parseBibliography(file string, data []byte) (citation.Bibliography, error) {
	references, err := bibtex.Parse(file, string(data))
	if err != nil {
		return citation.Bibliography{}, err
	}
	bibliography, err := citation.NewBibliography(references)
	if err != nil {
		return citation.Bibliography{}, fmt.Errorf("%s: %w", file, err)
	}
	return bibliography, nil
}

func load[T any](files fs.FS, file string, parse func(file string, data []byte) (T, error)) (T, error) {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		var nothing T
		return nothing, fmt.Errorf("%s/%w", Folder, err)
	}
	return parse(Folder+"/"+file, data)
}
