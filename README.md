# dt research blog

The source of [terbe.dev](https://terbe.dev): a personal blog set like a plain
text file, and the small Go program that builds it. Posts are Markdown, the
result is static HTML, and nothing needs a JavaScript toolchain.

- **Markdown for long posts:** sidenotes, BibTeX citations, callouts, figures,
  highlighted code that can be copied, and maths rendered to MathML at build
  time from LaTeX or, optionally, Typst.
- **One drawing on a 72-column grid:** IBM Plex Mono for structure and code,
  its duospace cut for sentences. Light and dark, with tags, search, a command
  palette and Helix-style keys (`?` on any page lists them).
- **RSS, giscus comments, a newsletter form**, and a CV kept in one YAML file and
  published as a page, as plain text and as a PDF.
- **A live preview** that follows the editor, drafts and scheduled posts, and a
  build that stops on broken links, missing media, unknown citations and
  formulas it cannot set.

[ARCHITECTURE.md](ARCHITECTURE.md) describes the program and the reasons behind
the design.

## Quick start

You need [Go](https://go.dev) 1.25 or newer and [just](https://just.systems), on
macOS or Linux.

```sh
just dev      # preview with drafts and live reload
just check    # lint, test and build: what every deploy has to pass
just build    # the public site, in dist/
just down     # stop the preview
```

`just` alone lists every recipe.

## Writing

```sh
just write "Post title"   # a new draft, with the preview, the browser and $EDITOR
just write post-title     # back to the same post
just publish post-title   # dates it today and runs every check
```

Posts are in `content/posts/`, projects in `content/projects/`, and their images
in `content/media/<slug>/`. On save the browser moves to the block that changed,
and a mistake shows as `file:line: what is wrong` over the last page that worked.
A post with a future `date` stays out of the site until a build on or after that
day.

Front matter is checked, and unknown keys are errors:

```yaml
title: Exploring Exponential Moving Average   # required
date: 2024-10-20                               # required
summary: One or two sentences.                 # required
updated: 2025-01-03
tags: [quant, fundamentals]      # only tags that content/site.yaml lists
draft: true
math: typst                      # default: latex
toc: false                       # default: shown from three ## headings
aliases: [/blog/posts/old-url]   # redirected; the first one names the comment thread
project: {period: "2025–", status: active, role: Author, repo: https://…, stack: [Go]}
```

The body is CommonMark and GFM, with:

| | |
|---|---|
| Sidenote | `text[^id]`, then `[^id]: note` |
| Citation | `[@Nash1950, p. 48]`, `[@a; @b]`, from `content/references.bib` |
| Maths | `$x$` on one line, `$$` on lines of their own; `\tag{1.3}`, `align*` |
| Abbreviation | `<abbr title="Exponential moving average">EMA</abbr>` |
| Figure | `![what it shows](/media/<slug>/plot.png "Caption")` |
| Animation | an animated WebP, as a figure or in a table cell |
| Callout | `> [!TLDR]`, `REMARK`, `CAVEAT`, `TAKEAWAY`, `QUESTION`, in either case |
| Code | ```` ```python title="a.py" hl="4-5,9" ```` |
| Private note | `<!-- … -->` is left out of the site, though not out of the repository |

Two drafts show all of it in the preview: `content/posts/typography-specimen.md`
and `typography-specimen-typst.md`.

**Callouts** say what a block is for, and each should read on its own:

- `TLDR`: the post in a few sentences.
- `REMARK`: an aside too long for the margin.
- `CAVEAT`: where something goes wrong, or stops holding.
- `TAKEAWAY`: something important, to keep.
- `QUESTION`: a question to the reader.

**Typst maths.** A post with `math: typst` writes its formulas in Typst between
the same dollar signs. New formulas need the `typst` command. Their MathML is
kept in `typst-math.json`, which `just typst` and `just publish` refresh and
which is committed, so a host needs no Typst.

### Editor link

`just lsp` is a small language server that ties an editor to the preview. Opening
a Markdown file shows its page, saving scrolls the browser to the first line that
changed, and Alt-click on a block in the page puts the cursor on its line. For
Helix, in `.helix/languages.toml`, beside the servers you already use:

```toml
[language-server.site-preview]
command = "just"
args = ["lsp"]

[[language]]
name = "markdown"
language-servers = ["marksman", "site-preview"]
```

## Making it your own

```
cmd/site/     the command-line program
internal/     its packages, one responsibility each
templates/    the pages
assets/       styles, a few small scripts and the fonts
content/      everything the site says
static/       the generated CV PDF
```

- `content/site.yaml` holds the title, author, address, social links, the set
  of tags, and the giscus and newsletter settings. Each key is explained in the
  file.
- `content/cv.yaml` is the only source of the CV, and its head documents the
  fields. Run `just cv` after changing it and commit the PDF, whose address is
  `PDFPath` in `internal/cv/cv.go`.
- The posts, projects, `pages/about.md`, media and `references.bib` in `content/`
  are the writing, under its own [licence](#licence).
- Colours, type size and measures are custom properties at the top of
  `assets/site.css`.

## Deploying

`dist/` is a static site that brings its own `_redirects` and `_headers`. This
repository deploys to Netlify on every push to `main`: `netlify.toml` runs the
same checks as `just check` and then builds, and a failure leaves the last good
deploy live. GitHub Actions runs `just check` on every push and pull request.

On any other static host the build command is `go run ./cmd/site build` and the
output directory is `dist`. Scheduled posts appear when a build runs, so run one
daily if you use them.

## Licence

- **The program** is under the [MIT licence](LICENSE).
- **The writing**, the author's own text and figures in `content/`, is under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/);
  [`content/LICENSE.md`](content/LICENSE.md) says how to give credit and what is
  left out.
- **The fonts**, IBM Plex and iA Writer Duo, are under the SIL Open Font License
  1.1, with its text beside them.
