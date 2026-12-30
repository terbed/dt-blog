package markdown_test

import (
	"image"
	"image/png"
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/citation"
	"terbe.dev/site/internal/highlight"
	"terbe.dev/site/internal/latex"
	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/media"
)

func renderer(t *testing.T, cfg *markdown.RendererConfig) *markdown.Renderer {
	t.Helper()
	bibliography, err := citation.NewBibliography([]citation.Reference{
		{Key: "Nash1950", Authors: []citation.Author{{Family: "Nash", Given: "John"}}, Title: "Points", Year: "1950"},
		{Key: "Xie2016", Authors: []citation.Author{{Family: "Xie", Given: "Yihui"}}, Title: "Bookdown", Year: "2016"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var plot strings.Builder
	if err := png.Encode(&plot, image.NewGray(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{
		"plot.png":  {Data: []byte(plot.String())},
		"graph.svg": {Data: []byte(`<svg viewBox="0 0 1 1" aria-labelledby="t"></svg>`)},
	}
	return markdown.NewRenderer(cfg, &markdown.RendererDeps{
		Math: latex.NewRenderer(), Code: highlight.NewHighlighter(),
		Media: media.NewLibrary(&media.LibraryDeps{Files: files}), References: bibliography,
	})
}

func source(text string) blog.Source {
	return blog.Source{File: "post.md", FirstLine: 10, Markdown: text}
}

func render(t *testing.T, text string) markdown.Document {
	t.Helper()
	document, err := renderer(t, &markdown.RendererConfig{}).Render(source(text))
	if err != nil {
		t.Fatal(err)
	}
	return document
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

func assertFails(t *testing.T, text, want string) {
	t.Helper()
	_, err := renderer(t, &markdown.RendererConfig{}).Render(source(text))
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want %s", err, want)
	}
}

func TestHeadingsNeverShareAnID(t *testing.T) {
	document := render(t, "## A\n\n## A\n\n## A 1\n")
	if document.Headings[1].ID != "a-1" || document.Headings[2].ID != "a-1-1" {
		t.Errorf("got %+v", document.Headings)
	}
}

const marker = `<a class="note-link" href="#note.1">[1]</a><button class="note-link" popovertarget="note.1">[1]</button>`

func TestNotes(t *testing.T) {
	t.Run("sit beside their anchor", func(t *testing.T) {
		document := render(t, "One[^a] two.\n\n[^a]: A *note* with $x$ inside.\n\n    And more.\n")
		assertContains(t, document.HTML, `popovertarget="note.1">[1]</button></span><span class="note" id="note.1"`)
		assertContains(t, document.HTML, `<span>A <em>note</em> with <math`)
		assertContains(t, document.HTML, `<span>And more.</span></span> two.</p>`)
		assertLacks(t, document.HTML, "footnotes")
	})
	t.Run("hold on to the word before their marker and the punctuation after it", func(t *testing.T) {
		document := render(t, "One[^a]. *Two*[^a], `three`[^a] and $x$[^a]\n\n[^a]: Note.\n")
		assertContains(t, document.HTML, "One<span class=\"unbroken\">\u2060"+marker+`.</span><span class="note" id="note.1"`)
		assertContains(t, document.HTML, "<em>Two</em><span class=\"unbroken\">\u2060"+marker+`,</span> `)
		assertContains(t, document.HTML, "<code>three</code><span class=\"unbroken\">\u2060"+marker+`</span> and `)
		assertContains(t, document.HTML, "and <span class=\"unbroken\">\u2060<math")
		assertContains(t, document.HTML, `</math>`+marker+`</span></p>`)
	})
	t.Run("let go of a formula that may fill the line", func(t *testing.T) {
		document := render(t, "So $a + b + c + d + e + f + g + h$[^a].\n\n[^a]: Note.\n")
		assertContains(t, document.HTML, "</math><span class=\"unbroken\">\u2060"+marker)
	})
	t.Run("must be defined", func(t *testing.T) {
		assertFails(t, "\nOne[^gone] two.", "post.md:11: note [^gone] is not defined")
	})
	t.Run("hold paragraphs only", func(t *testing.T) {
		assertFails(t, "One[^a].\n\n[^a]: - list\n", "a note holds paragraphs only")
	})
	t.Run("become end notes in the feed", func(t *testing.T) {
		document, err := renderer(t, &markdown.RendererConfig{Edition: markdown.Feed}).Render(source("One[^a].\n\n[^a]: Note.\n"))
		if err != nil {
			t.Fatal(err)
		}
		assertContains(t, document.HTML, `<div class="footnotes"`)
		assertLacks(t, document.HTML, "popover")
	})
}

func TestCitations(t *testing.T) {
	t.Run("carry a label and a locator", func(t *testing.T) {
		assertContains(t, render(t, "Nash [@Nash1950, p. 48].").HTML,
			"Nash <a class=\"cite\" id=\"cite.Nash50.1\" href=\"#ref.Nash50\">[Nash50, p.\u00a048]</a>.")
	})
	t.Run("collect the works they cite, once", func(t *testing.T) {
		document := render(t, "[@Xie2016; @Nash1950] and [@Nash1950].")
		if len(document.References) != 2 || document.References[0].Label != "Nash50" || len(document.References[0].Citations) != 2 {
			t.Errorf("got %+v", document.References)
		}
	})
	t.Run("must be in the bibliography", func(t *testing.T) {
		assertFails(t, "Text\n[@Nobody1999].", "post.md:11: unknown citation @Nobody1999")
	})
}

func TestMath(t *testing.T) {
	t.Run("is inline between dollars", func(t *testing.T) {
		document := render(t, "Let $x_1$ be, not \\$5, cost $5 or $10.")
		assertContains(t, document.HTML, "Let <math display=\"inline\">")
		assertContains(t, document.HTML, "not $5, cost $5 or $10.")
		if !document.HasMath {
			t.Error("the page does not know it has maths")
		}
	})
	t.Run("keeps the punctuation that follows it", func(t *testing.T) {
		document := render(t, "Let $x$, then.")
		assertContains(t, document.HTML, `<span class="unbroken"><math display="inline">`)
		assertContains(t, document.HTML, `</math>,</span> then.`)
	})
	t.Run("keeps the parenthesis that opens before it", func(t *testing.T) {
		document := render(t, "Roots ($r_1 = 1$ and more).")
		assertContains(t, document.HTML, `Roots <span class="unbroken">(<math`)
	})
	t.Run("shows equation numbers beside display formulas", func(t *testing.T) {
		assertContains(t, render(t, "$$\na = b \\tag{1.1}\n$$\n").HTML, `</math></div><span class="number">(1.1)</span></div>`)
	})
	t.Run("works inside a callout", func(t *testing.T) {
		document := render(t, "> [!REMARK]\n> Text:\n>\n> $$\n> a\n> $$\n")
		assertContains(t, document.HTML, `<div class="equation">`)
	})
	t.Run("reports the line it cannot read", func(t *testing.T) {
		assertFails(t, "Fine $x$.\n\nBut $\\nosuch$.", "post.md:12: ")
	})
	t.Run("must close", func(t *testing.T) {
		assertFails(t, "$$\nx\n", "the $$ block never closes")
	})
}

func TestFigures(t *testing.T) {
	t.Run("carry their size and caption", func(t *testing.T) {
		assertContains(t, render(t, `![A plot](/media/plot.png "What it shows")`).HTML,
			`<figure><a href="/media/plot.png"><img src="/media/plot.png" alt="A plot" width="40" height="30" loading="lazy" decoding="async"></a><figcaption>What it shows</figcaption></figure>`)
	})
	t.Run("inline drawings with their description", func(t *testing.T) {
		assertContains(t, render(t, `![A graph](/media/graph.svg)`).HTML, `<svg viewBox="0 0 1 1" aria-label="A graph"></svg>`)
	})
	t.Run("must exist", func(t *testing.T) {
		assertFails(t, "![Gone](/media/gone.png)", "post.md:10: image /media/gone.png does not exist")
	})
}

func TestCallouts(t *testing.T) {
	t.Run("are labelled", func(t *testing.T) {
		assertContains(t, render(t, "> [!CAVEAT]\n> Mind the *gap*.").HTML,
			"<aside class=\"callout\" role=\"note\" aria-label=\"CAVEAT\"><p class=\"label\">CAVEAT</p><div>\n<p>Mind the <em>gap</em>.</p>")
	})
	t.Run("say what a block is for", func(t *testing.T) {
		document := render(t, "> [!TLDR]\n> a\n\n> [!REMARK]\n> b\n\n> [!TAKEAWAY]\n> c\n\n> [!QUESTION]\n> d\n")
		assertContains(t, document.HTML, `<p class="label">TLDR</p>`)
		assertContains(t, document.HTML, `<p class="label">REMARK</p>`)
		assertContains(t, document.HTML, `<p class="label">TAKEAWAY</p>`)
		assertContains(t, document.HTML, `<p class="label">QUESTION</p>`)
	})
	t.Run("take their kind in either case", func(t *testing.T) {
		assertContains(t, render(t, "> [!tldr]\n> Short.").HTML, `<p class="label">TLDR</p>`)
	})
	t.Run("have a closed set of kinds and name it", func(t *testing.T) {
		assertFails(t, "> [!note]\n> x", "unknown callout [!note]: the kinds are TLDR, REMARK, CAVEAT, TAKEAWAY, QUESTION")
	})
	t.Run("leave plain quotations alone", func(t *testing.T) {
		assertContains(t, render(t, "> Words.").HTML, "<blockquote>")
	})
}

func TestCode(t *testing.T) {
	t.Run("may have a title and marked lines", func(t *testing.T) {
		document := render(t, "```python title=\"a.py\" hl=\"2\"\nx = a\ny = b\n```\n")
		assertContains(t, document.HTML, `<figure class="code"><figcaption>a.py</figcaption>`)
		assertContains(t, document.HTML, "<mark>y = b\n</mark>")
	})
	t.Run("rejects attributes nobody defined", func(t *testing.T) {
		assertFails(t, "```python linenos=\"1\"\nx\n```", `unknown code fence attribute "linenos"`)
	})
}

func TestHeadings(t *testing.T) {
	t.Run("get stable, unique ids and a link", func(t *testing.T) {
		document := render(t, "## 1. Hunter’s *EMA*\n\n## 1. Hunter’s EMA\n")
		assertContains(t, document.HTML, `<h2 id="1-hunters-ema" aria-labelledby="1-hunters-ema:text"><span id="1-hunters-ema:text">1. Hunter’s <em>EMA</em></span><a class="anchor" href="#1-hunters-ema" aria-label="Link to this section">§</a></h2>`)
		if document.Headings[0].Text != "1. Hunter’s EMA" || document.Headings[1].ID != "1-hunters-ema-1" {
			t.Errorf("got %+v", document.Headings)
		}
	})
	t.Run("leave the first level to the title", func(t *testing.T) {
		assertFails(t, "# Title", "headings start at ##")
	})
}

func TestAbbreviations(t *testing.T) {
	t.Run("can be focused, and spell themselves out once", func(t *testing.T) {
		assertContains(t, render(t, `An <abbr title="Exponential moving average">EMA</abbr>.`).HTML,
			`An <span class="abbr" tabindex="0" data-title="Exponential moving average"><abbr title="Exponential moving average">EMA</abbr></span>.`)
	})
	t.Run("without a title are left alone", func(t *testing.T) {
		assertContains(t, render(t, `An <abbr>EMA</abbr>.`).HTML, `An <abbr>EMA</abbr>.`)
	})
	t.Run("stay plain in the feed", func(t *testing.T) {
		document, err := renderer(t, &markdown.RendererConfig{Edition: markdown.Feed}).Render(source(`<abbr title="A">B</abbr>`))
		if err != nil {
			t.Fatal(err)
		}
		assertContains(t, document.HTML, `<p><abbr title="A">B</abbr></p>`)
	})
	t.Run("must close", func(t *testing.T) {
		assertFails(t, "One\n\n<abbr title=\"A\">B", "post.md:12: the abbreviation never closes")
	})
	t.Run("do not nest", func(t *testing.T) {
		assertFails(t, `<abbr title="A">B <abbr title="C">D</abbr></abbr>`, "an abbreviation cannot contain another")
	})
}

func TestAPlainNumberIsNotMaths(t *testing.T) {
	document := render(t, "About $14\\%$ of ($0.5$), by $(1.3)$.")
	assertContains(t, document.HTML, "<p>About 14% of (0.5), by (1.3).</p>")
	if document.HasMath {
		t.Error("the page would load the maths font")
	}
}

func TestSignsAreNotWords(t *testing.T) {
	if words := render(t, "One -- two: $x = 1 + y$.").Words; words != 5 {
		t.Errorf("got %d words", words)
	}
}

func TestPassagesReadFormulasAsText(t *testing.T) {
	document := render(t, "Where $y_t$ is.\n\n$$\na = \\frac{b}{2} \\tag{1.3}\n$$\n")
	if document.Passages[0].Text != "Where y_t is." || document.Passages[1].Text != "a = b/2 (1.3)" {
		t.Errorf("got %+v", document.Passages)
	}
}

func TestTypographyStaysOutOfCodeAndMath(t *testing.T) {
	document := render(t, "\"It's\" 48--49 --- `\"a\" -- b` $f'$")
	assertContains(t, document.HTML, "&ldquo;It&rsquo;s&rdquo; 48&ndash;49 &mdash; <code>&quot;a&quot; -- b</code>")
	assertContains(t, document.HTML, "′</mo>")
}

func TestPassagesRememberWhereTheyWereWritten(t *testing.T) {
	document := render(t, "Intro words.\n\n## Part\n\nBody with\n$x$ here.\n")
	if len(document.Passages) != 3 {
		t.Fatalf("got %+v", document.Passages)
	}
	last := document.Passages[2]
	if last.Anchor != "part" || last.Line != 14 || last.Text != "Body with x here." {
		t.Errorf("got %+v", last)
	}
	if document.Words != 7 {
		t.Errorf("got %d words", document.Words)
	}
}

func TestLinksRememberTheirLine(t *testing.T) {
	links := render(t, "One\n\nTwo\n[there](/writing/).\n").Links
	if len(links) != 1 || links[0].Target != "/writing/" || links[0].Line != 13 {
		t.Errorf("got %+v", links)
	}
}

func TestPreviewBlocksCarryTheirSourceLine(t *testing.T) {
	document, err := renderer(t, &markdown.RendererConfig{SourceLines: true}).Render(source("One.\n\n## Two\n\n- three\n\n$$\nx\n$$\n"))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, document.HTML, `<p data-line="10">`)
	assertContains(t, document.HTML, `<h2 id="two" data-line="12" aria-labelledby="two:text">`)
	assertContains(t, document.HTML, `<li data-line="14">`)
	assertContains(t, document.HTML, `<div class="equation" data-line="17">`)
}
