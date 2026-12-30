package content_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/content"
)

func site() fstest.MapFS {
	return fstest.MapFS{
		"site.yaml": {Data: []byte("title: dt research blog\nwordmark: dt\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\ntimezone: Europe/Budapest\nbase_url: https://terbe.dev\nlicence: {name: L, url: 'https://example.com/by/'}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")},
		"cv.yaml":   {Data: []byte("name: D\nheadline: H\nemail: d@e.f\n")},

		"references.bib": {Data: []byte("@book{Xie2016, title={B}, author={Xie, Yihui}, year={2016}}")},
		"pages/about.md": {Data: []byte("---\ntitle: About\ndate: 2026-08-10\nsummary: S\n---\n\nHello.\n")},
	}
}

func loadPost(file, header string) (blog.Post, error) {
	files := site()
	files[file] = &fstest.MapFile{Data: []byte("---\n" + header + "---\n\nBody.\n")}
	loaded, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	if err != nil {
		return blog.Post{}, err
	}
	return loaded.Library.Posts[0], nil
}

func assertFails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want %s", err, want)
	}
}

const minimal = "title: A\ndate: 2024-01-01\nsummary: S\n"

func TestAPostIsReadCompletely(t *testing.T) {
	post, err := loadPost("projects/tool.md", minimal+"updated: 2024-02-01\ntags: [a, b-c]\ndraft: true\ntoc: false\naliases: [/old/tool/]\nproject:\n  status: active\n  stack: [Go]\n")
	if err != nil {
		t.Fatal(err)
	}
	if post.Path() != "/projects/tool/" || post.Updated.String() != "2024-02-01" || !post.Draft || post.OutlineRule != blog.OutlineNever {
		t.Errorf("got %+v", post)
	}
	if post.Aliases[0] != "/old/tool" || post.Project.Status != blog.Active || post.Tags[1] != "b-c" {
		t.Errorf("got %+v", post)
	}
	if post.Source.FirstLine != 14 || post.Source.Markdown != "\nBody.\n" {
		t.Errorf("got %+v", post.Source)
	}
}

func TestMathsIsLaTeXUnlessThePostAsksForTypst(t *testing.T) {
	plain, plainErr := loadPost("posts/a.md", minimal)
	typst, typstErr := loadPost("posts/a.md", minimal+"math: typst\n")
	if plainErr != nil || typstErr != nil {
		t.Fatal(plainErr, typstErr)
	}
	if plain.Source.Notation != blog.LaTeX || typst.Source.Notation != blog.Typst {
		t.Errorf("got %s and %s", plain.Source.Notation, typst.Source.Notation)
	}
}

func TestFrontMatterIsSetLikeThePost(t *testing.T) {
	post, err := loadPost("projects/a.md", "title: \"\\\"It's\\\" 48--49\"\ndate: 2024-01-01\nsummary: I've begun...\nproject:\n  role: Dan's\n")
	if err != nil {
		t.Fatal(err)
	}
	if post.Title != "“It’s” 48–49" || post.Summary != "I’ve begun…" || post.Project.Role != "Dan’s" {
		t.Errorf("got %q, %q, %q", post.Title, post.Summary, post.Project.Role)
	}
}

func TestFrontMatterMistakesNameFileAndLine(t *testing.T) {
	t.Run("an unknown key", func(t *testing.T) {
		_, err := loadPost("posts/a.md", minimal+"layout: wide\n")
		assertFails(t, err, "posts/a.md:5: field layout not found")
	})
	t.Run("an impossible date", func(t *testing.T) {
		_, err := loadPost("posts/a.md", "title: A\ndate: 2024-13-01\nsummary: S\n")
		assertFails(t, err, "posts/a.md:3: ")
	})
	t.Run("a missing summary", func(t *testing.T) {
		_, err := loadPost("posts/a.md", "title: A\ndate: 2024-01-01\n")
		assertFails(t, err, "posts/a.md:1: the front matter has no summary")
	})
	t.Run("a summary nobody wrote", func(t *testing.T) {
		_, err := loadPost("posts/a.md", "title: A\ndate: 2024-01-01\nsummary: TODO one or two sentences\n")
		assertFails(t, err, "write the summary before publishing")
	})
	t.Run("a shouting tag", func(t *testing.T) {
		_, err := loadPost("posts/a.md", minimal+"tags: [Finance]\n")
		assertFails(t, err, "posts/a.md:5: ")
	})
	t.Run("an unknown status", func(t *testing.T) {
		_, err := loadPost("projects/a.md", minimal+"project:\n  status: paused\n")
		assertFails(t, err, "projects/a.md:6: ")
	})
	t.Run("an unknown maths notation", func(t *testing.T) {
		_, err := loadPost("posts/a.md", minimal+"math: asciimath\n")
		assertFails(t, err, "posts/a.md:5: maths is written in latex or typst")
	})
	t.Run("a project block on a post", func(t *testing.T) {
		_, err := loadPost("posts/a.md", minimal+"project:\n  role: Author\n")
		assertFails(t, err, "only files in projects/")
	})
}

func TestEveryBrokenFileIsReportedAtOnce(t *testing.T) {
	files := site()
	files["posts/a.md"] = &fstest.MapFile{Data: []byte("no front matter")}
	files["posts/b.md"] = &fstest.MapFile{Data: []byte("---\ntitle: B\n")}
	_, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	assertFails(t, err, "posts/a.md:1: ")
	assertFails(t, err, "posts/b.md:1: ")
}

func TestTheSiteHasATitleAndAWordmark(t *testing.T) {
	loaded, err := content.NewLoader(&content.LoaderDeps{Files: site()}).Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Site.Title != "dt research blog" || loaded.Site.Wordmark != "dt" {
		t.Errorf("got %q and %q", loaded.Site.Title, loaded.Site.Wordmark)
	}
}

func TestASiteWithoutAWordmarkIsRefused(t *testing.T) {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: []byte("title: dt research blog\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\ntimezone: Europe/Budapest\nbase_url: https://terbe.dev\nlicence: {name: L, url: 'https://example.com/by/'}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")}
	_, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	assertFails(t, err, "content/site.yaml:1: title, wordmark, author")
}

func TestSiteAddressMustBeUsableAsAPrefix(t *testing.T) {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: []byte("title: dt research blog\nwordmark: dt\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\ntimezone: Europe/Budapest\nbase_url: https://terbe.dev/\nlicence: {name: L, url: 'https://example.com/by/'}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")}
	_, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	assertFails(t, err, "base_url")
}

func TestTheLicenceNeedsAnAddress(t *testing.T) {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: []byte("title: dt research blog\nwordmark: dt\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\ntimezone: Europe/Budapest\nbase_url: https://terbe.dev\nlicence: {name: L}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")}
	_, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	assertFails(t, err, "content/site.yaml:1: licence needs a name and a url")
}

func loadFiles(files fstest.MapFS) (content.Content, error) {
	return content.NewLoader(&content.LoaderDeps{Files: files}).Load()
}

func withZone(line string) fstest.MapFS {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: []byte("title: dt research blog\nwordmark: dt\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\nbase_url: https://terbe.dev\n" + line + "licence: {name: L, url: 'https://example.com/by/'}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")}
	return files
}

func TestTheTimezoneIsCheckedAtItsLine(t *testing.T) {
	t.Run("a zone that does not exist", func(t *testing.T) {
		_, err := loadFiles(withZone("timezone: Europe/Budapset\n"))
		assertFails(t, err, `content/site.yaml:8: "Europe/Budapset" is not a time zone like Europe/Budapest`)
	})
	t.Run("the zone of whatever machine builds", func(t *testing.T) {
		_, err := loadFiles(withZone("timezone: Local\n"))
		assertFails(t, err, `content/site.yaml:8: "Local" is not a time zone like Europe/Budapest`)
	})
	t.Run("no zone", func(t *testing.T) {
		_, err := loadFiles(withZone(""))
		assertFails(t, err, "timezone")
	})
}

func TestPostsKeepToTheTagsTheSiteLists(t *testing.T) {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: append(files["site.yaml"].Data, "tags: [finance, coding]\n"...)}
	files["posts/a.md"] = &fstest.MapFile{Data: []byte("---\n" + minimal + "tags: [coding]\n---\n\nBody.\n")}
	if _, err := loadFiles(files); err != nil {
		t.Fatal(err)
	}
	files["posts/b.md"] = &fstest.MapFile{Data: []byte("---\n" + minimal + "tags: [finance, rust]\n---\n\nBody.\n")}
	_, err := loadFiles(files)
	assertFails(t, err, `content/posts/b.md:1: tag "rust" is not in the set that content/site.yaml lists: finance, coding`)
}

func TestTheCoffeeLinkIsAnAddress(t *testing.T) {
	files := site()
	files["site.yaml"] = &fstest.MapFile{Data: append(files["site.yaml"].Data, "social: {coffee: ko-fi.com/x}\n"...)}
	_, err := loadFiles(files)
	assertFails(t, err, "content/site.yaml:1: social.coffee must start with https://")
}
