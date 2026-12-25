package hosting_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/hosting"
)

func TestRedirects(t *testing.T) {
	t.Run("send every alias to its post, with and without the slash", func(t *testing.T) {
		redirects, err := hosting.Redirects([]blog.Post{{Slug: "ema", Aliases: []string{"/blog/posts/ema"}}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		got := string(hosting.WriteRedirects(redirects))
		if !strings.HasSuffix(got, "/blog/posts/ema /writing/ema/ 301\n/blog/posts/ema/ /writing/ema/ 301\n") {
			t.Errorf("got %s", got)
		}
	})
	t.Run("cannot be claimed twice", func(t *testing.T) {
		_, err := hosting.Redirects([]blog.Post{
			{Slug: "a", Aliases: []string{"/old"}, Source: blog.Source{File: "posts/a.md"}},
			{Slug: "b", Aliases: []string{"/old"}, Source: blog.Source{File: "posts/b.md"}},
		}, nil)
		if err == nil || err.Error() != "posts/b.md:1: alias /old already belongs to posts/a.md" {
			t.Errorf("got %v", err)
		}
	})
}

func headers(t *testing.T, newsletter blog.Newsletter) string {
	t.Helper()
	data, err := hosting.WriteHeaders(newsletter)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestHeaders(t *testing.T) {
	t.Run("allow nothing external but giscus", func(t *testing.T) {
		got := headers(t, blog.Newsletter{})
		if strings.Count(got, "https://") != strings.Count(got, "https://giscus.app") {
			t.Errorf("got %s", got)
		}
	})
	t.Run("allow no inline styles", func(t *testing.T) {
		got := headers(t, blog.Newsletter{})
		if !strings.Contains(got, "; style-src 'self' https://giscus.app; ") {
			t.Errorf("got %s", got)
		}
	})
	t.Run("share the comments theme and the fonts with giscus alone", func(t *testing.T) {
		got := headers(t, blog.Newsletter{})
		if !strings.Contains(got, "\n/assets/giscus.*\n  Access-Control-Allow-Origin: https://giscus.app\n/assets/fonts/*\n  Access-Control-Allow-Origin: https://giscus.app\n") {
			t.Errorf("got %s", got)
		}
		if strings.Count(got, "Access-Control-Allow-Origin") != 2 {
			t.Errorf("more is shared: %s", got)
		}
	})
	t.Run("let the newsletter form post to its provider", func(t *testing.T) {
		got := headers(t, blog.Newsletter{Action: "https://eocampaign1.com/form/x"})
		if !strings.Contains(got, "form-action 'self' https://eocampaign1.com;") {
			t.Errorf("got %s", got)
		}
		if !strings.Contains(got, "connect-src 'self' https://eocampaign1.com;") {
			t.Errorf("got %s", got)
		}
	})
	t.Run("serve sources as text", func(t *testing.T) {
		got := headers(t, blog.Newsletter{})
		if !strings.Contains(got, "\n/writing/*.md\n  Content-Type: text/plain; charset=utf-8\n") {
			t.Errorf("got %s", got)
		}
	})
}

func TestSitemapListsAbsoluteAddresses(t *testing.T) {
	modified, err := blog.ParseDate("2024-10-20")
	if err != nil {
		t.Fatal(err)
	}
	data, err := hosting.WriteSitemap(blog.Site{BaseURL: "https://terbe.dev"}, []hosting.Address{{Path: "/"}, {Path: "/cv/", Modified: modified}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<loc>https://terbe.dev/cv/</loc>\n  <lastmod>2024-10-20</lastmod>") {
		t.Errorf("got %s", data)
	}
}
