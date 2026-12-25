package hosting

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"

	"terbe.dev/site/internal/blog"
)

type Redirect struct {
	From string
	To   string
}

const theSite = "the site"

// Redirects are applied before files, so an alias on an address in use would hide it. An empty source is the site itself.
func Redirects(posts []blog.Post, sources map[string]string) ([]Redirect, error) {
	redirects := []Redirect{{From: "/resume", To: "/cv/"}, {From: "/blog", To: "/writing/"}}
	owners := map[string]string{"/resume": theSite, "/blog": theSite}
	for address, source := range sources {
		owners[strings.TrimSuffix(address, "/")] = cmp.Or(source, theSite)
	}
	for _, post := range posts {
		for _, alias := range post.Aliases {
			if owner, taken := owners[alias]; taken {
				return nil, fmt.Errorf("%s:1: alias %s already belongs to %s", post.Source.File, alias, owner)
			}
			owners[alias] = post.Source.File
			redirects = append(redirects, Redirect{From: alias, To: post.Path()})
		}
	}
	return redirects, nil
}

func WriteRedirects(redirects []Redirect) []byte {
	var out strings.Builder
	for _, redirect := range redirects {
		fmt.Fprintf(&out, "%s %s 301\n%s/ %s 301\n", redirect.From, redirect.To, redirect.From, redirect.To)
	}
	return []byte(out.String())
}

// Cloudflare reads at most 100 rules, so sources are matched by folder and never one by one.
var plainText = []string{"/cv.txt", blog.Writing.Path() + "*.md", blog.Projects.Path() + "*.md"}

// The theme of the comments and its fonts load inside giscus's own page, which is another origin.
var sharedWithGiscus = []string{"/assets/giscus.*", "/assets/fonts/*"}

func WriteHeaders(newsletter blog.Newsletter) ([]byte, error) {
	newsletterTargets := "'self'"
	if newsletter.Configured() {
		action, err := url.Parse(newsletter.Action)
		if err != nil {
			return nil, fmt.Errorf("newsletter.action: %w", err)
		}
		newsletterTargets += " https://" + action.Host
	}
	policy := strings.Join([]string{
		"default-src 'none'",
		"script-src 'self' " + blog.GiscusOrigin,
		"style-src 'self' " + blog.GiscusOrigin,
		"img-src 'self' data:",
		"font-src 'self'",
		"connect-src " + newsletterTargets,
		"frame-src " + blog.GiscusOrigin,
		"form-action " + newsletterTargets,
		"base-uri 'none'",
		"frame-ancestors 'none'",
	}, "; ")
	var out strings.Builder
	fmt.Fprintf(&out, `/*
  Content-Security-Policy: %s
  X-Content-Type-Options: nosniff
  X-Frame-Options: DENY
  Referrer-Policy: strict-origin-when-cross-origin
  Permissions-Policy: camera=(), microphone=(), geolocation=()
  Strict-Transport-Security: max-age=31536000
/assets/*
  Cache-Control: public, max-age=31536000, immutable
`, policy)
	for _, path := range sharedWithGiscus {
		fmt.Fprintf(&out, "%s\n  Access-Control-Allow-Origin: %s\n", path, blog.GiscusOrigin)
	}
	for _, path := range plainText {
		fmt.Fprintf(&out, "%s\n  Content-Type: text/plain; charset=utf-8\n", path)
	}
	return []byte(out.String()), nil
}

func WriteRobots(site blog.Site) []byte {
	return []byte("User-agent: *\nAllow: /\n\nSitemap: " + site.URL("/sitemap.xml") + "\n")
}

type Address struct {
	Path     string
	Modified blog.Date
}

func WriteSitemap(site blog.Site, addresses []Address) ([]byte, error) {
	type entry struct {
		Location string `xml:"loc"`
		Modified string `xml:"lastmod,omitempty"`
	}
	sitemap := struct {
		XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		Entries []entry  `xml:"url"`
	}{}
	for _, address := range addresses {
		listed := entry{Location: site.URL(address.Path)}
		if !address.Modified.IsZero() {
			listed.Modified = address.Modified.String()
		}
		sitemap.Entries = append(sitemap.Entries, listed)
	}
	body, err := xml.MarshalIndent(sitemap, "", " ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), append(body, '\n')...), nil
}
