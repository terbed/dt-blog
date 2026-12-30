package pages_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/pages"
)

type unhashed struct{}

func (unhashed) URL(name string) (string, error) { return "/assets/" + name, nil }

func composer(t *testing.T, cfg *pages.ComposerConfig) *pages.Composer {
	t.Helper()
	composer, err := pages.NewComposer(cfg, &pages.ComposerDeps{Templates: os.DirFS("../../templates"), Assets: unhashed{}})
	if err != nil {
		t.Fatal(err)
	}
	return composer
}

func site() blog.Site {
	return blog.Site{Title: "dt research blog", Wordmark: "dt", Author: "Dániel Terbe", BaseURL: "https://terbe.dev", Language: "en", Description: "D", Giscus: blog.Giscus{Repository: "a/b"}}
}

func post(t *testing.T, cfg *pages.ComposerConfig, document markdown.Document) string {
	t.Helper()
	published, err := blog.ParseDate("2024-10-20")
	if err != nil {
		t.Fatal(err)
	}
	listed := pages.Listed{Post: blog.Post{Slug: "ema", Title: "EMA </script>", Published: published, Summary: "S", Aliases: []string{"/blog/posts/ema"}}, Words: 1234}
	html, err := composer(t, cfg).Post(pages.Post{Listed: listed, Document: document})
	if err != nil {
		t.Fatal(err)
	}
	return string(html)
}

func assertContains(t *testing.T, text, want string) {
	t.Helper()
	if !strings.Contains(text, want) {
		t.Errorf("no %s in\n%s", want, text)
	}
}

func assertLacks(t *testing.T, text, unwanted string) {
	t.Helper()
	if strings.Contains(text, unwanted) {
		t.Errorf("unexpected %s in\n%s", unwanted, text)
	}
}

func TestPostMetadata(t *testing.T) {
	page := post(t, &pages.ComposerConfig{Site: site()}, markdown.Document{})
	assertContains(t, page, `<link rel="canonical" href="https://terbe.dev/writing/ema/">`)
	assertContains(t, page, `"datePublished":"2024-10-20"`)
	assertContains(t, page, `1,234 words, 6 min`)
	assertLacks(t, page, "noindex")
	if strings.Count(page, "</script>") != strings.Count(page, "<script") {
		t.Error("the title escapes its script")
	}
}

func TestTheTabIsTitledAfterTheSite(t *testing.T) {
	t.Run("alone on the home page", func(t *testing.T) {
		html, err := composer(t, &pages.ComposerConfig{Site: site()}).Home(pages.Home{})
		if err != nil {
			t.Fatal(err)
		}
		assertContains(t, string(html), `<title>dt research blog</title>`)
		assertContains(t, string(html), `<meta property="og:site_name" content="dt research blog">`)
	})
	t.Run("after the page everywhere else", func(t *testing.T) {
		html, err := composer(t, &pages.ComposerConfig{Site: site()}).Tags(nil)
		if err != nil {
			t.Fatal(err)
		}
		assertContains(t, string(html), `<title>tags – dt research blog</title>`)
	})
}

func TestTheWordmarkIsNotTheTitle(t *testing.T) {
	html, err := composer(t, &pages.ComposerConfig{Site: site()}).Home(pages.Home{})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(html), `aria-label="dt, home">dt</a>`)
	assertContains(t, string(html), `<p>dt – Dániel Terbe, `)
}

func TestPostsStateTheirLicence(t *testing.T) {
	licensed := site()
	licensed.Licence = blog.Licence{Name: "CC BY 4.0", URL: "https://example.com/by/"}
	page := post(t, &pages.ComposerConfig{Site: licensed}, markdown.Document{})
	assertContains(t, page, `<link rel="license" href="https://example.com/by/">`)
	assertContains(t, page, `<dt>licence</dt><dd><a href="https://example.com/by/" rel="license">CC BY 4.0</a>`)
	assertContains(t, page, `"license":"https://example.com/by/"`)
}

func TestOtherPagesDoNotStateALicence(t *testing.T) {
	html, err := composer(t, &pages.ComposerConfig{Site: site()}).About(pages.About{})
	if err != nil {
		t.Fatal(err)
	}
	assertLacks(t, string(html), "licen")
}

func TestTheMathFontIsOnlyLoadedForMaths(t *testing.T) {
	cfg := &pages.ComposerConfig{Site: site()}
	assertLacks(t, post(t, cfg, markdown.Document{}), "math.css")
	assertContains(t, post(t, cfg, markdown.Document{HasMath: true}), "math.css")
}

func TestComments(t *testing.T) {
	t.Run("are a link while giscus is not configured", func(t *testing.T) {
		page := post(t, &pages.ComposerConfig{Site: site()}, markdown.Document{})
		assertContains(t, page, `<a href="https://github.com/a/b/discussions">`)
		assertLacks(t, page, "data-term")
	})
	t.Run("keep the thread of the old address", func(t *testing.T) {
		configured := site()
		configured.Giscus = blog.Giscus{Repository: "a/b", RepositoryID: "R", Category: "C", CategoryID: "I"}
		assertContains(t, post(t, &pages.ComposerConfig{Site: configured}, markdown.Document{}), `<div class="giscus" data-repo="a/b" data-repo-id="R" data-category="C" data-category-id="I" data-mapping="specific" data-term="blog/posts/ema" data-theme="/assets/giscus.css"></div>`)
	})
}

func home(t *testing.T, site blog.Site) string {
	t.Helper()
	html, err := composer(t, &pages.ComposerConfig{Site: site}).Home(pages.Home{})
	if err != nil {
		t.Fatal(err)
	}
	return string(html)
}

func TestTheNewsletterForm(t *testing.T) {
	configured := site()
	configured.Newsletter = blog.Newsletter{Action: "https://example.com/list", EmailField: "field_0", HoneypotField: "hp"}
	t.Run("is absent without an endpoint", func(t *testing.T) {
		page := home(t, site())
		assertLacks(t, page, "<form")
		assertLacks(t, page, "<input")
		assertLacks(t, page, "honeypot")
	})
	t.Run("posts plain HTML to the provider from the home page", func(t *testing.T) {
		page := home(t, configured)
		assertContains(t, page, `<form action="https://example.com/list" method="post">`)
		assertContains(t, page, `type="email" name="field_0"`)
		assertContains(t, page, `name="hp" tabindex="-1"`)
		assertContains(t, page, `<button>subscribe</button>`)
	})
	t.Run("answers in the page", func(t *testing.T) {
		assertLacks(t, home(t, site()), "subscribe.js")
		page := home(t, configured)
		assertContains(t, page, `<script src="/assets/subscribe.js" defer></script>`)
		assertContains(t, page, `<p class="answer" role="status"></p>`)
	})
	t.Run("invites the reader of a post, above the comments", func(t *testing.T) {
		page := post(t, &pages.ComposerConfig{Site: configured}, markdown.Document{})
		assertContains(t, page, `<form action="https://example.com/list" method="post">`)
		assertContains(t, page, `<script src="/assets/subscribe.js" defer></script>`)
		if invitation, comments := strings.Index(page, `class="subscribe"`), strings.Index(page, `class="comments"`); invitation > comments {
			t.Error("the invitation is below the comments")
		}
	})
	t.Run("but not of a project, and not without an endpoint", func(t *testing.T) {
		project, err := composer(t, &pages.ComposerConfig{Site: configured}).Post(pages.Post{Listed: pages.Listed{Post: blog.Post{Section: blog.Projects, Slug: "p", Title: "P"}}})
		if err != nil {
			t.Fatal(err)
		}
		assertLacks(t, string(project), "<form")
		assertLacks(t, post(t, &pages.ComposerConfig{Site: site()}, markdown.Document{}), `class="subscribe"`)
	})
}

func TestTheHomePageGivesAContactAddress(t *testing.T) {
	reachable := site()
	reachable.Social.Email = "a@b.c"
	page := home(t, reachable)
	assertContains(t, page, `<h2>Contact</h2>`)
	assertContains(t, page, `<a href="mailto:a@b.c">a@b.c</a>`)
	assertLacks(t, page, "Bugs")
}

func TestAReaderCanSayThanksWithACoffee(t *testing.T) {
	assertLacks(t, home(t, site()), "coffee")
	thanked := site()
	thanked.Social.Coffee = "https://example.com/coffee"
	assertContains(t, home(t, thanked), `If something here was useful, you can <a href="https://example.com/coffee">buy me a coffee</a>.`)
}

func TestSeeAlsoLinksTheSourceAndRepeatsNothingAbove(t *testing.T) {
	open := site()
	open.Source = "https://example.com/source"
	_, seeAlso, _ := strings.Cut(home(t, open), `<h2>See also</h2>`)
	assertContains(t, seeAlso, `<a href="/cv.txt">cv.txt</a>, <a href="https://example.com/source">source</a>, `)
	assertLacks(t, seeAlso, `href="/feed.xml"`)
	assertLacks(t, seeAlso, `href="/tags/"`)
}

func TestThePreviewIsNotIndexed(t *testing.T) {
	assertContains(t, post(t, &pages.ComposerConfig{Site: site(), Preview: true}, markdown.Document{}), `<meta name="robots" content="noindex">`)
}

func TestNavigationMarksTheSectionYouAreIn(t *testing.T) {
	html, err := composer(t, &pages.ComposerConfig{Site: site()}).Tags(nil)
	if err != nil {
		t.Fatal(err)
	}
	assertLacks(t, string(html), "aria-current")
	assertContains(t, post(t, &pages.ComposerConfig{Site: site()}, markdown.Document{}), `<a href="/writing/" aria-current="true">writing</a>`)
}

func TestShownAddressesBreakAfterSlashes(t *testing.T) {
	linked := site()
	linked.Social.GitHub = "https://github.com/terbed/a&b"
	html, err := composer(t, &pages.ComposerConfig{Site: linked}).About(pages.About{})
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, string(html), `<a href="https://github.com/terbed/a&amp;b" rel="me">github.com/<wbr>terbed/<wbr>a&amp;b</a>`)
}

func TestABrokenTemplateIsReported(t *testing.T) {
	_, err := pages.NewComposer(&pages.ComposerConfig{}, &pages.ComposerDeps{Templates: fstest.MapFS{"base.html": {Data: []byte("{{")}}, Assets: unhashed{}})
	if err == nil {
		t.Error("accepted")
	}
}
