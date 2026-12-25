package generator_test

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"terbe.dev/site/internal/content"
	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/cvtext"
	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/highlight"
	"terbe.dev/site/internal/latex"
	"terbe.dev/site/internal/typst"
)

const repository = "../../"

type blankPDF struct{}

func (blankPDF) PDF(cv.CV) ([]byte, error) { return []byte("%PDF-"), nil }

func committedTypst() *typst.CacheFile {
	return typst.NewCacheFile(&typst.CacheFileConfig{Path: repository + "typst-math.json"})
}

func generate(ctx context.Context, cfg *generator.Config, contents fs.FS) (generator.Output, error) {
	return generateAt(ctx, cfg, contents, time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
}

func generateAt(ctx context.Context, cfg *generator.Config, contents fs.FS, moment time.Time) (generator.Output, error) {
	media, err := fs.Sub(contents, "media")
	if err != nil {
		return generator.Output{}, err
	}
	return generator.New(cfg, &generator.Deps{
		Loader: content.NewLoader(&content.LoaderDeps{Files: contents}), Media: media,
		Templates: os.DirFS(repository + "templates"), Assets: os.DirFS(repository + "assets"),
		Math: latex.NewRenderer(), Code: highlight.NewHighlighter(), CVDocument: blankPDF{},
		Typesetter: typst.NewTypesetter(&typst.TypesetterConfig{}, &typst.TypesetterDeps{Cache: committedTypst()}),
		CVText:     cvtext.NewWriter(&cvtext.WriterConfig{Columns: 78}),
		Now:        func() time.Time { return moment },
	}).Generate(ctx)
}

func small() fstest.MapFS {
	return fstest.MapFS{
		"site.yaml":              {Data: []byte("title: dt research blog\nwordmark: dt\nauthor: D\nmanual: M\ndescription: X\nlanguage: en\ntimezone: Europe/Budapest\nbase_url: https://terbe.dev\nlicence: {name: L, url: 'https://example.com/by/'}\ngiscus: {repo: a/b}\nfeed: {title: F}\n")},
		"cv.yaml":                {Data: []byte("name: D\nheadline: H\nemail: d@e.f\n")},
		"references.bib":         {Data: []byte("")},
		"media/unfinished.txt":   {Data: []byte("")},
		"pages/about.md":         {Data: []byte("---\ntitle: About\ndate: 2026-01-01\nsummary: S\n---\n\nHello.\n")},
		"posts/public.md":        {Data: []byte("---\ntitle: Public\ndate: 2026-01-01\nsummary: S\ntags: [quant]\naliases: [/old/public]\n---\n\nHello.\n\n<!-- private plan -->\n")},
		"posts/unfinished.md":    {Data: []byte("---\ntitle: Unfinished\ndate: 2026-01-01\nsummary: S\ntags: [secret]\ndraft: true\naliases: [/old/unfinished]\n---\n\nHello.\n")},
		"posts/tomorrow.md":      {Data: []byte("---\ntitle: Tomorrow\ndate: 2026-06-02\nsummary: S\n---\n\nHello.\n")},
		"projects/instrument.md": {Data: []byte("---\ntitle: Instrument\ndate: 2025-01-01\nsummary: S\n---\n\nHello.\n")},
	}
}

func build(t *testing.T, cfg *generator.Config, contents fs.FS) generator.Output {
	t.Helper()
	output, err := generate(t.Context(), cfg, contents)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func everything(output generator.Output) string {
	var text strings.Builder
	for _, name := range slices.Sorted(maps.Keys(output.Files)) {
		text.WriteString(name + "\n")
		text.Write(output.Files[name])
	}
	return text.String()
}

func TestThePublicSiteHasNoTraceOfWhatIsNotPublished(t *testing.T) {
	output := build(t, &generator.Config{}, small())
	published := everything(output)
	if output.Published != 2 || output.Files["/writing/public/index.html"] == nil {
		t.Fatalf("published %d posts", output.Published)
	}
	if strings.Contains(strings.ToLower(published), "unfinished") || strings.Contains(published, "/tags/secret/") {
		t.Error("a draft leaked")
	}
	if strings.Contains(strings.ToLower(published), "tomorrow") {
		t.Error("a future post leaked")
	}
	if strings.Contains(published, "private plan") {
		t.Error("a private comment leaked")
	}
	if strings.Contains(published, "data-line") || strings.Contains(published, "__dev") {
		t.Error("preview markup leaked")
	}
}

func assertTomorrow(t *testing.T, moment time.Time, published bool) {
	t.Helper()
	output, err := generateAt(t.Context(), &generator.Config{}, small(), moment)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := output.Files["/writing/tomorrow/index.html"]; found != published {
		t.Errorf("published is %t at %s", found, moment)
	}
}

func TestAPostAppearsWhenItsDayBeginsInTheSitesTimezone(t *testing.T) {
	t.Run("while the machine is still on the day before", func(t *testing.T) {
		assertTomorrow(t, time.Date(2026, 6, 1, 22, 0, 0, 0, time.UTC), true)
	})
	t.Run("and not before, though the machine is already on the day", func(t *testing.T) {
		assertTomorrow(t, time.Date(2026, 6, 2, 11, 59, 0, 0, time.FixedZone("UTC+14", 14*60*60)), false)
	})
}

func TestThePreviewShowsDraftsAndHidesFromSearchEngines(t *testing.T) {
	output := build(t, &generator.Config{Preview: true}, small())
	page := string(output.Files["/writing/unfinished/index.html"])
	if !strings.Contains(page, "[+]") || !strings.Contains(page, `<meta name="robots" content="noindex">`) || !strings.Contains(page, "data-line=") {
		t.Errorf("got %s", page)
	}
	if output.Files["/writing/tomorrow/index.html"] == nil {
		t.Error("the future post is missing")
	}
	if output.PageOf["content/posts/unfinished.md"] != "/writing/unfinished/" {
		t.Errorf("got %v", output.PageOf)
	}
}

func TestTheCommandPaletteDoesNotKnowDrafts(t *testing.T) {
	data := string(build(t, &generator.Config{}, small()).Files["/palette.json"])
	if !strings.Contains(data, `"label":"Public"`) || strings.Contains(data, "Unfinished") || strings.Contains(data, "Tomorrow") || strings.Contains(data, "secret") {
		t.Errorf("got %s", data)
	}
}

func TestOldAddressesLeadToTheirPosts(t *testing.T) {
	redirects := string(build(t, &generator.Config{}, small()).Files["/_redirects"])
	if !strings.Contains(redirects, "/old/public /writing/public/ 301\n") || !strings.Contains(redirects, "/resume /cv/ 301\n") {
		t.Errorf("got %s", redirects)
	}
}

func TestHeaderRulesDoNotGrowWithTheNumberOfPosts(t *testing.T) {
	contents := small()
	before := build(t, &generator.Config{}, contents)
	contents["posts/another.md"] = &fstest.MapFile{Data: []byte("---\ntitle: Another\ndate: 2026-01-02\nsummary: S\n---\n\nHello.\n")}
	after := build(t, &generator.Config{}, contents)
	if after.Published != before.Published+1 {
		t.Fatalf("published %d, then %d", before.Published, after.Published)
	}
	if string(before.Files["/_headers"]) != string(after.Files["/_headers"]) {
		t.Errorf("one more post changed the rules to\n%s", after.Files["/_headers"])
	}
}

func TestABrokenLinkStopsTheBuildAtItsLine(t *testing.T) {
	contents := small()
	contents["posts/public.md"] = &fstest.MapFile{Data: []byte("---\ntitle: Public\ndate: 2026-01-01\nsummary: S\n---\n\nSee [this](/writing/unfinished/).\n")}
	_, err := generate(t.Context(), &generator.Config{}, contents)
	if err == nil || !strings.Contains(err.Error(), "content/posts/public.md:7: link /writing/unfinished/ leads nowhere") {
		t.Errorf("got %v", err)
	}
}

func withPost(front, body string) fstest.MapFS {
	contents := small()
	contents["posts/public.md"] = &fstest.MapFile{Data: []byte("---\ntitle: Public\ndate: 2026-01-01\nsummary: S\n" + front + "---\n\n" + body)}
	return contents
}

func assertRefused(t *testing.T, contents fs.FS, want string) {
	t.Helper()
	_, err := generate(t.Context(), &generator.Config{}, contents)
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want %s", err, want)
	}
}

func TestAnAliasCannotTakeAnAddressOfTheSite(t *testing.T) {
	t.Run("from a page with a source", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/about]\n", "Hello.\n"), "content/posts/public.md:1: alias /about already belongs to content/pages/about.md")
	})
	t.Run("from another post", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/projects/instrument/]\n", "Hello.\n"), "content/posts/public.md:1: alias /projects/instrument already belongs to content/projects/instrument.md")
	})
	t.Run("from its own post", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/writing/public]\n", "Hello.\n"), "alias /writing/public already belongs to content/posts/public.md")
	})
	t.Run("from a page the site makes", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/tags]\n", "Hello.\n"), "content/posts/public.md:1: alias /tags already belongs to the site")
	})
	t.Run("from a file", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/sitemap.xml]\n", "Hello.\n"), "content/posts/public.md:1: alias /sitemap.xml already belongs to the site")
	})
	t.Run("from the CV as text", func(t *testing.T) {
		assertRefused(t, withPost("aliases: [/cv.txt]\n", "Hello.\n"), "content/posts/public.md:1: alias /cv.txt already belongs to the site")
	})
	t.Run("from the CV as a PDF", func(t *testing.T) {
		assertRefused(t, withPost("aliases: ["+cv.PDFPath+"]\n", "Hello.\n"), "content/posts/public.md:1: alias "+cv.PDFPath+" already belongs to the site")
	})
}

func TestHeadingsMayShareAWordWithTheTemplate(t *testing.T) {
	contents := withPost("", "## Comments\n\n## References\n\n## Main\n\n## Email\n\n## Dark paper\n\n## Note 1\n\nHello[^1].\n\n[^1]: Note.\n")
	page := string(build(t, &generator.Config{}, contents).Files["/writing/public/index.html"])
	if !strings.Contains(page, `<h2 id="comments"`) || !strings.Contains(page, `<h2 id="note-1"`) {
		t.Errorf("got %s", page)
	}
}

func TestAMissingFileInRawHTMLIsReportedAtItsLine(t *testing.T) {
	t.Run("in a block", func(t *testing.T) {
		assertRefused(t, withPost("", "Hello.\n\n<div>\n<img src=\"/lost.png\">\n</div>\n"), "content/posts/public.md:10: link /lost.png leads nowhere")
	})
	t.Run("in a paragraph", func(t *testing.T) {
		assertRefused(t, withPost("", "Hello\nthere <a href=\"/lost/?a=1&amp;b=2\">x</a>.\n"), "content/posts/public.md:8: link /lost/?a=1&b=2 leads nowhere")
	})
}

func TestTheRealContentBuildsDraftsIncluded(t *testing.T) {
	output := build(t, &generator.Config{Preview: true}, os.DirFS(repository+"content"))
	site := everything(output)
	if strings.Contains(site, "<merror") {
		t.Error("a formula did not render")
	}
	if strings.Contains(string(output.Files["/writing/exponentially-weighted-moving-average/index.html"]), "$") {
		t.Error("a dollar sign was left in the moving average post")
	}
}

func TestAnInterruptedBuildHasNoOutput(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	stop()
	output, err := generate(ctx, &generator.Config{}, small())
	if !errors.Is(err, context.Canceled) || len(output.Files) != 0 {
		t.Errorf("got %d files and %v", len(output.Files), err)
	}
}

func TestTwoBuildsAreIdentical(t *testing.T) {
	contents := os.DirFS(repository + "content")
	if everything(build(t, &generator.Config{}, contents)) != everything(build(t, &generator.Config{}, contents)) {
		t.Error("the same input gave different output")
	}
}

type countingTypst struct{}

func (countingTypst) Version(context.Context) (string, error) { return "0", nil }
func (countingTypst) Compile(_ context.Context, document string) (string, string, error) {
	return strings.Repeat("<article><math></math></article>", strings.Count(document, `#html.elem("article")`)), "", nil
}

type refreshed struct{ typst.Record }

func (r *refreshed) Load() (typst.Record, error) { return r.Record, nil }
func (r *refreshed) Save(record typst.Record) error {
	r.Record = record
	return nil
}

func TestTheCommittedTypstFormulasAreExactlyThoseOfTheContent(t *testing.T) {
	loaded, err := content.NewLoader(&content.LoaderDeps{Files: os.DirFS(repository + "content")}).Load()
	if err != nil {
		t.Fatal(err)
	}
	committed, err := committedTypst().Load()
	if err != nil {
		t.Fatal(err)
	}
	fresh := &refreshed{}
	typesetter := typst.NewTypesetter(&typst.TypesetterConfig{}, &typst.TypesetterDeps{Compiler: countingTypst{}, Cache: fresh})
	if err := typesetter.Refresh(t.Context(), generator.TypstFormulas(loaded.Library)); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(slices.Sorted(maps.Keys(committed.Formulas)), slices.Sorted(maps.Keys(fresh.Formulas))) {
		t.Error("typst-math.json does not match the content; run just typst")
	}
}
