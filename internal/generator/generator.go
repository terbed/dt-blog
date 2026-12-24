package generator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"strings"
	"time"

	"terbe.dev/site/internal/assets"
	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/citation"
	"terbe.dev/site/internal/content"
	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/feed"
	"terbe.dev/site/internal/hosting"
	"terbe.dev/site/internal/links"
	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/media"
	"terbe.dev/site/internal/pages"
	"terbe.dev/site/internal/palette"
	"terbe.dev/site/internal/search"
	"terbe.dev/site/internal/timeline"
)

const (
	textPath   = "/cv.txt"
	newestHome = 8
)

type Loader interface {
	Load() (content.Content, error)
}

type CVDocument interface {
	PDF(resume cv.CV) ([]byte, error)
}

type CVText interface {
	Write(resume cv.CV) string
}

type Typesetter interface {
	Typeset(ctx context.Context, formulas []markdown.Formula) (markdown.Math, error)
}

type Config struct {
	Preview bool
}

type Deps struct {
	Loader     Loader
	Media      fs.FS
	Templates  fs.FS
	Assets     fs.FS
	Math       markdown.Math
	Typesetter Typesetter
	Code       markdown.Code
	CVDocument CVDocument
	CVText     CVText
	Now        func() time.Time
}

type Generator struct {
	preview bool
	deps    Deps
}

func New(cfg *Config, deps *Deps) *Generator {
	return &Generator{preview: cfg.Preview, deps: *deps}
}

type Output struct {
	Files     map[string][]byte
	PageOf    map[string]string
	Published int
}

type run struct {
	*Generator
	content  content.Content
	library  blog.Library
	web      *markdown.Renderer
	feed     *markdown.Renderer
	composer *pages.Composer
	bundle   *assets.Bundle
	posts    []renderedPost
	output   Output
	pages    []links.Page
}

type renderedPost struct {
	blog.Post
	document markdown.Document
}

func (p renderedPost) listed() pages.Listed {
	return pages.Listed{Post: p.Post, Words: p.document.Words}
}

func (g *Generator) Generate(ctx context.Context) (Output, error) {
	run, err := g.prepare(ctx)
	if err != nil {
		return Output{}, err
	}
	if err := run.renderPosts(ctx); err != nil {
		return Output{}, err
	}
	for _, step := range []func() error{
		run.writeAssets, run.writeHome, run.writeSections, run.writePosts, run.writeTags,
		run.writeAbout, run.writeCV, run.writeSearch, run.writePalette, run.writeNotFound, run.writeFeed, run.writeMedia, run.writeHosting, run.writeRedirects, run.checkLinks,
	} {
		if err := ctx.Err(); err != nil {
			return Output{}, err
		}
		if err := step(); err != nil {
			return Output{}, err
		}
	}
	return run.output, nil
}

func (g *Generator) prepare(ctx context.Context) (*run, error) {
	loaded, err := g.deps.Loader.Load()
	if err != nil {
		return nil, err
	}
	bundle, err := assets.Load(g.deps.Assets)
	if err != nil {
		return nil, err
	}
	composer, err := pages.NewComposer(
		&pages.ComposerConfig{Site: loaded.Site, Preview: g.preview},
		&pages.ComposerDeps{Templates: g.deps.Templates, Assets: bundle},
	)
	if err != nil {
		return nil, err
	}
	library := loaded.Library
	if !g.preview {
		library = library.VisibleOn(loaded.Site.Today(g.deps.Now()))
	}
	typst, err := g.deps.Typesetter.Typeset(ctx, TypstFormulas(library))
	if err != nil {
		return nil, err
	}
	return &run{
		Generator: g, content: loaded, library: library, bundle: bundle, composer: composer,
		web:    g.renderer(markdown.Web, loaded.Bibliography, typst),
		feed:   g.renderer(markdown.Feed, loaded.Bibliography, typst),
		output: Output{Files: map[string][]byte{}, PageOf: map[string]string{}, Published: len(library.Posts)},
	}, nil
}

func TypstFormulas(library blog.Library) []markdown.Formula {
	reader := markdown.NewRenderer(&markdown.RendererConfig{}, &markdown.RendererDeps{})
	sources := []blog.Source{library.About.Source}
	for _, post := range library.Posts {
		sources = append(sources, post.Source)
	}
	var formulas []markdown.Formula
	for _, source := range sources {
		if source.Notation == blog.Typst {
			formulas = append(formulas, reader.Formulas(source)...)
		}
	}
	return formulas
}

func (g *Generator) renderer(edition markdown.Edition, bibliography citation.Bibliography, typst markdown.Math) *markdown.Renderer {
	return markdown.NewRenderer(
		&markdown.RendererConfig{Edition: edition, SourceLines: g.preview && edition == markdown.Web},
		&markdown.RendererDeps{
			Math: g.deps.Math, Typst: typst, Code: g.deps.Code, References: bibliography,
			Media: media.NewLibrary(&media.LibraryDeps{Files: g.deps.Media}),
		},
	)
}

func (r *run) renderPosts(ctx context.Context) error {
	var problems []error
	for _, post := range r.library.Newest() {
		if err := ctx.Err(); err != nil {
			return err
		}
		document, err := r.web.Render(post.Source)
		r.posts, problems = append(r.posts, renderedPost{Post: post, document: document}), append(problems, err)
	}
	return errors.Join(problems...)
}

func (r *run) add(path string, data []byte) error {
	if _, taken := r.output.Files[path]; taken {
		return fmt.Errorf("two pages want the address %s", path)
	}
	r.output.Files[path] = data
	return nil
}

func (r *run) addPage(path string, source blog.Source, document markdown.Document) func([]byte, error) error {
	return func(html []byte, err error) error {
		if err != nil {
			return err
		}
		origins := map[string]links.Origin{}
		for _, link := range document.Links {
			origins[link.Target] = links.Origin{File: source.File, Line: link.Line}
		}
		r.pages = append(r.pages, links.Page{Path: path, File: source.File, HTML: string(html), Origins: origins})
		if source.File != "" {
			r.output.PageOf[source.File] = path
		}
		return r.add(path+"index.html", html)
	}
}

func (r *run) addComposed(path string) func([]byte, error) error {
	return r.addPage(path, blog.Source{}, markdown.Document{})
}

func (r *run) writeAssets() error {
	maps.Copy(r.output.Files, r.bundle.Files())
	return nil
}

func (r *run) writeMedia() error {
	return fs.WalkDir(r.deps.Media, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !r.mentions("/media/"+name) {
			return err
		}
		data, err := fs.ReadFile(r.deps.Media, name)
		if err != nil {
			return err
		}
		return r.add("/media/"+name, data)
	})
}

// Media of unpublished posts stays out: only files that some output names are copied.
func (r *run) mentions(address string) bool {
	for _, data := range r.output.Files {
		if bytes.Contains(data, []byte(address)) {
			return true
		}
	}
	return false
}

func (r *run) writeHome() error {
	home := pages.Home{Tags: r.library.Tags(), Writing: r.listed(blog.Writing), Projects: r.listed(blog.Projects)}
	home.Writing = home.Writing[:min(len(home.Writing), newestHome)]
	home.Projects = home.Projects[:min(len(home.Projects), newestHome)]
	return r.addComposed("/")(r.composer.Home(home))
}

func (r *run) writeSections() error {
	return errors.Join(r.writeSection(blog.Writing), r.writeSection(blog.Projects))
}

func (r *run) writeSection(section blog.Section) error {
	return r.addComposed(section.Path())(r.composer.Section(pages.Section{Section: section, Posts: r.listed(section), Tags: r.library.TagsIn(section)}))
}

func (r *run) writePosts() error {
	return errors.Join(r.writePostsIn(blog.Writing), r.writePostsIn(blog.Projects))
}

func (r *run) writePostsIn(section blog.Section) error {
	posts := r.in(section)
	for index, post := range posts {
		page := pages.Post{Listed: post.listed(), Document: post.document}
		if index > 0 {
			page.Newer = &posts[index-1].Post
		}
		if index+1 < len(posts) {
			page.Older = &posts[index+1].Post
		}
		if err := r.addPage(post.Path(), post.Source, post.document)(r.composer.Post(page)); err != nil {
			return err
		}
		if err := r.add(post.SourcePath(), []byte(post.Source.Published)); err != nil {
			return err
		}
	}
	return nil
}

func (r *run) writeTags() error {
	tags := r.library.Tags()
	for _, tag := range tags {
		listed := pages.Tag{Name: tag.Name}
		for _, post := range tag.Posts {
			listed.Posts = append(listed.Posts, r.find(post).listed())
		}
		if err := r.addComposed(tag.Path())(r.composer.Tag(listed)); err != nil {
			return err
		}
	}
	return r.addComposed("/tags/")(r.composer.Tags(tags))
}

func (r *run) writeAbout() error {
	about := r.library.About
	document, err := r.web.Render(about.Source)
	if err != nil {
		return err
	}
	return r.addPage("/about/", about.Source, document)(r.composer.About(pages.About{Page: about, Document: document, CV: cv.PDFPath}))
}

// PrintedCV leaves the site, so it carries the address of the page it came from.
func PrintedCV(loaded content.Content) cv.CV {
	site := loaded.Site
	address := cv.Link{Label: strings.TrimPrefix(site.URL("/cv/"), "https://"), URL: site.URL("/cv/")}
	return loaded.CV.ReplacingLinks(site.FormerCVs, address)
}

func (r *run) writeCV() error {
	former := r.content.Site.FormerCVs
	online := r.content.CV.ReplacingLinks(former)
	printed := PrintedCV(r.content)
	pdf, err := r.deps.CVDocument.PDF(printed)
	if err != nil {
		return err
	}
	page := pages.CV{CV: online, Experience: timeline.Experience(online.Experience), Education: timeline.Education(online.Education), PDF: cv.PDFPath, Text: textPath}
	return errors.Join(
		r.add(cv.PDFPath, pdf),
		r.add(textPath, []byte(r.deps.CVText.Write(printed))),
		r.addPage("/cv/", blog.Source{File: content.Folder + "/cv.yaml"}, markdown.Document{})(r.composer.CV(page)),
	)
}

func (r *run) writeSearch() error {
	var entries []search.Entry
	var listed []pages.Listed
	for _, post := range r.posts {
		entries, listed = append(entries, search.NewEntry(post.Post, post.document)), append(listed, post.listed())
	}
	index, err := search.Write(entries)
	if err != nil {
		return err
	}
	page, err := r.composer.Search(pages.Search{Posts: listed, Tags: r.library.Tags()})
	return errors.Join(r.add(pages.SearchIndexPath, index), r.addComposed("/search/")(page, err))
}

func (r *run) writePalette() error {
	data, err := palette.Write(palette.Entries(r.library))
	if err != nil {
		return err
	}
	return r.add(pages.PalettePath, data)
}

func (r *run) writeNotFound() error {
	html, err := r.composer.NotFound()
	if err != nil {
		return err
	}
	r.pages = append(r.pages, links.Page{Path: "/404.html", HTML: string(html)})
	return r.add("/404.html", html)
}

func (r *run) writeFeed() error {
	var items []feed.Item
	for _, post := range r.posts {
		document, err := r.feed.Render(post.Source)
		if err != nil {
			return err
		}
		items = append(items, feed.Item{Post: post.Post, HTML: document.HTML})
	}
	stylesheet, err := r.bundle.URL("feed.css")
	if err != nil {
		return err
	}
	data, err := feed.Write(r.content.Site, stylesheet, items)
	if err != nil {
		return err
	}
	return r.add("/feed.xml", data)
}

func (r *run) writeHosting() error {
	addresses := []hosting.Address{{Path: "/"}, {Path: "/writing/"}, {Path: "/projects/"}, {Path: "/tags/"}, {Path: "/about/", Modified: r.library.About.Updated}, {Path: "/cv/"}, {Path: "/search/"}}
	for _, post := range r.posts {
		modified := post.Published
		if !post.Updated.IsZero() {
			modified = post.Updated
		}
		addresses = append(addresses, hosting.Address{Path: post.Path(), Modified: modified})
	}
	for _, tag := range r.library.Tags() {
		addresses = append(addresses, hosting.Address{Path: tag.Path()})
	}
	headers, err := hosting.WriteHeaders(r.content.Site.Newsletter)
	if err != nil {
		return err
	}
	sitemap, err := hosting.WriteSitemap(r.content.Site, addresses)
	return errors.Join(err,
		r.add("/_headers", headers), r.add("/robots.txt", hosting.WriteRobots(r.content.Site)), r.add("/sitemap.xml", sitemap),
	)
}

func (r *run) writeRedirects() error {
	sources := map[string]string{}
	for file := range r.output.Files {
		sources[file] = ""
		sources[strings.TrimSuffix(file, "index.html")] = ""
	}
	for source, page := range r.output.PageOf {
		sources[page] = source
	}
	redirects, err := hosting.Redirects(r.library.Posts, sources)
	if err != nil {
		return err
	}
	return r.add("/_redirects", hosting.WriteRedirects(redirects))
}

func (r *run) checkLinks() error {
	files := map[string]bool{}
	for path := range r.output.Files {
		files[path] = true
	}
	return links.Check(links.Site{Pages: r.pages, Files: files})
}

func (r *run) in(section blog.Section) []renderedPost {
	var posts []renderedPost
	for _, post := range r.posts {
		if post.Section == section {
			posts = append(posts, post)
		}
	}
	return posts
}

func (r *run) listed(section blog.Section) []pages.Listed {
	var listed []pages.Listed
	for _, post := range r.in(section) {
		listed = append(listed, post.listed())
	}
	return listed
}

func (r *run) find(wanted blog.Post) renderedPost {
	for _, post := range r.posts {
		if post.Path() == wanted.Path() {
			return post
		}
	}
	panic("a tag lists a post that was never rendered: " + wanted.Path())
}
