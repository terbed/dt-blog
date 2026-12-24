# terbe.dev, plaintext

A personal blog that is a beautifully typeset text file, and the small Go
program that sets it. This file is what you need to write and publish;
[ARCHITECTURE.md](ARCHITECTURE.md) says how the program works and why the site
looks as it does.

You need [Go](https://go.dev) 1.25 or newer and [just](https://just.systems), on
macOS or Linux. The program compiles for Windows but has never run there, and the
recipes need a Unix shell. Optional: Helix for the [editor link](#editor-link),
`typst` for new formulas in [Typst posts](#typst-maths-optional), `uv` for
`just mathfont`.

## Writing a post

```sh
just write "Post title"     # draft, preview, browser and editor in one go
just write post-title       # later: back to the same post
just publish post-title     # when the summary is written: dates it and checks everything
just down                   # stops the preview
```

Plain `just` lists every recipe, in the order of this loop.

`just publish` ends with the files to commit; pushing them to `main` deploys.

Save, and the browser goes to the page and to the block you changed, within
about half a second. A mistake shows as `file:line: what is wrong` over the last
page that worked. Drafts carry Helix's own mark for unsaved work, `[+]`.

If `just publish` finds a mistake, it names it and puts the file back as it was. To
schedule a post, remove `draft: true` and set a future `date` by hand instead: it
stays out of `dist/` until a build on or after that day.

| Recipe | |
|---|---|
| `just write "Title"` | Starts a draft, or opens the one that has this title, with the preview running and the page in the browser; then becomes `$VISUAL`, or else `$EDITOR`. `just write "Title" project` for a project. An existing slug, or the path of its file, opens that post or project; anything else is a title. The preview stays until `just down`. |
| `just dev` | Preview with drafts and live reload. Run it again whenever you like: it reports the running preview, or replaces it when the Go code has changed. If port 8803 is taken it uses the next free one. `-open=false`; `-port 8804` for exactly that port. |
| `just down` | Stops this folder's preview, on any port and also when Helix started it. `-port 8804` stops the one there, whichever folder it shows. |
| `just publish <slug>` | Removes `draft: true`, sets `date` to today, refreshes the formulas of a [Typst post](#typst-maths-optional) and runs `just check`. Never runs git. |
| `just check` | `just lint`, `just test` and `just build`: what GitHub runs, and the same checks as Netlify's. |
| `just new "Title"` | Only creates the draft and prints its path, for scripts: `hx $(just new "Title")`. Never overwrites. |
| `just build` | Public site into `dist/`. |
| `just cv` | Regenerates the CV PDF. `just build` renders it afresh, compares, and refuses a stale one; only the compression may differ, since that varies between Go releases. |
| `just typst` | Regenerates `typst-math.json`, the formulas of [Typst posts](#typst-maths-optional). |
| `just mathfont` | Cuts the maths font to the characters listed in `assets/math.css`. Needs `uv`; `just test` says when to run it. |
| `just test`, `just lint` | Tests; `gofmt` and `go vet`. |
| `just lsp` | The editor link below; Helix starts it. |

### Helix

`~/.config/helix/config.toml`, so that the preview follows your typing (Helix
saves when you leave insert mode):

```toml
[editor.auto-save.after-delay]
enable = true
timeout = 500
```

`just write` starts the preview. For posts opened any other way, run `just dev` in a
terminal split, or let the editor start it:

### Editor link

Create `.helix/languages.toml` in this repository, or add the same to your global
file, `~/.config/helix/languages.toml`.
Helix replaces the server list, so keep the servers you already use:

```toml
[language-server.site-preview]
command = "just"
args = ["lsp"]

[[language]]
name = "markdown"
language-servers = ["marksman", "site-preview"]
```

Start `hx` from the repository. Then:

- opening a Markdown file finds this folder's preview, whatever its port, or starts
  one, and shows the file's page; such a preview stops ten seconds after the last editor closes,
  or with `just down`, and then open editors wait for the next `just dev`;
- saving scrolls the browser to the first line that changed;
- `space a`, **Show in browser**, shows the block under the cursor;
- Alt-click on a block in the page puts the editor's cursor on its line.

The preview's output goes to `.preview/editor-preview.log`.

## Syntax

CommonMark and GFM, with front matter that is checked (unknown keys are errors):

```yaml
title: Exploring Exponential Moving Average   # required
date: 2024-10-20                               # required
summary: One or two sentences.                 # required
updated: 2025-01-03
tags: [fundamentals, quant]
draft: true
math: typst                      # default: latex; see "Typst maths"
toc: false                       # default: shown from three ## headings
aliases: [/blog/posts/old-url]   # redirected; the first one names the comment thread
project: {period: "2025–", status: active, role: Author, repo: https://…, stack: [Go]}
```

| | |
|---|---|
| Sidenote | `text[^id]`, then `[^id]: note`. Paragraphs only; a list or code block in a note is an error. |
| Citation | `[@Nash1950, p. 48]`, `[@a; @b]`, from `content/references.bib` |
| Maths | `$x$` on one line; `$$` on lines of their own; `\tag{1.3}`, `align*`, `\color{teal}{x}` |
| Abbreviation | `<abbr title="Exponential moving average">EMA</abbr>`: spelled out on hover, focus and tap |
| Figure | `![what it shows](/media/<slug>/plot.png "Caption")`; SVG files are inlined, and may not hold `<style>` or `style=` |
| Callout | `> [!NOTE]`, `TIP`, `IMPORTANT`, `WARNING`, `CAUTION` |
| Code | ```` ```python title="a.py" hl="4-5,9" ```` |
| Private note | `<!-- … -->` is left out of the site, but anyone can read it in this repository |

`/media/<slug>/plot.png` is the file `content/media/<slug>/plot.png`, where
`<slug>` is the name of the post's own file without `.md`. Create the folder for a
post's first image; `just new` does not.

A private note is cut from the page, the feed, the search index and the published
`.md`. Inside a code span or a closed code fence it is code, not a note: it stays,
and readers see it. Where the build cannot tell, it stops and names the line: a
note that never closes or holds another `<!--`, a `-->` without a note, a note in
an indented block or an unclosed fence, one in the front matter. The rest of the
front matter is published in the `.md` too, `#` comments included. An SVG file is
published as it is.

Quotes, dashes and `...` are set in posts, front matter, captions, `site.yaml`
and `cv.yaml` alike. A `$…$` that holds only a number (`$-1$`, `$0.5$`, `$14\%$`)
or an equation reference (`$(1.3)$`) is set as text, not as maths.

The build fails, naming the line, on broken links and anchors, missing media,
unknown citations, undefined notes, unreadable maths and duplicate addresses,
aliases included.

## The CV

`content/cv.yaml` is the only source of `/cv/`, `/cv.txt` and the PDF; its head
documents the fields. Run `just cv` after changing it and commit the PDF.
Experience and Education are listed by end date, newest first and ongoing entries
on top, whatever their order in the file.

## Typst maths (optional)

1. Write with `math: typst` in the front matter; the dollar signs stay.
2. Preview with `just dev`, which needs the `typst` command for new formulas.
3. Commit `typst-math.json` with the post. `just publish` refreshes it; for a draft or
   a later correction, run `just typst` first.

```
$$
y_t &= (1 - alpha)^t marked(y_0) \
&= 1 #tag("1.3")
$$
```

`just typst` alone writes that file. `just build` only reads it, so a host needs
no Typst, and `just test` fails when it does not match the content exactly.
`content/posts/typography-specimen-typst.md` is an example.

- `marked` `solid` `dashed` `dotted` `double` `dim` are the marks that LaTeX
  posts reach through `\color`. Typst's own colours stop the build. A new mark
  is a line in `internal/typst/helpers.typ`, its assertion in `helpers_test.go`
  and its `.m-` rule in `assets/math.css`.
- `#tag("1.3")` numbers a display formula.
- **Upgrading Typst.** `just dev` says when the installed version is not the one
  the file was made with (0.15.1). Run `just typst` and review the diff and the
  specimen.
- **Not matched to LaTeX**: delimiters grow only around fractions, matrices and
  the like, where LaTeX obeys `\left`; sub- and superscripts are set tighter;
  `:=` is one character; `mat(align: …)` is ignored; a number is always centred
  on its block; a long inline formula finds fewer places to break on a phone.
- To remove Typst altogether, see [ARCHITECTURE.md](ARCHITECTURE.md#removing-typst).

## Keys

Helix's grammar, on every page, never while you type in a field:

| | |
|---|---|
| `/` | grep: the status line becomes the prompt, `enter` opens, `esc` cancels |
| `:` | palette: pages, posts, projects, tags and commands, fuzzy |
| `g` then `h` `w` `p` `a` `c` `t` | home, writing, projects, about, cv, tags |
| `g g`, `g e` | top, end |
| `j` `k` | three lines |
| `ctrl-d` `ctrl-u` | half a page, on a Mac only: elsewhere browsers use them |
| `]` `[` | newer post, older post |
| `t`, `?`, `esc` | cycle light, dark and auto; list the keys; close |

Keys and commands are one list, `actions` in `assets/keys.js`. An entry with
`keys` is bound and shows under `?`, or under `g` if its keys start with `g `;
every entry without `keyOnly` is in the palette, before or after the posts and
tags that `/palette.json` adds.

`keys on/off` in the palette, or the button under `? keys` in the status line,
turns all of them off for people who dictate, and the browser remembers it. The
`? keys` button always works and turns them back on.

`space` is not bound, because readers page through long posts with it.

## Changing the look

Everything below is declared in `:root` at the top of `assets/site.css`. The light
colours are repeated further down that file, under `@supports not`, for browsers
without `light-dark()`.

| Variable | |
|---|---|
| `--size`, `--leading` | Type size and line height; every height follows. Phones and print set their own pair, under `width < 40rem` and `print`. |
| `--text`, `--measure` | Columns of prose; columns of everything else. |
| `--indent`, `--equation-indent` | Where quotations, callouts and captions start, and where display equations do; phones set the second to nothing. |
| `--gutter`, `--margin`, `--note-size` | The margin column and the notes in it. |
| `--paper`, `--ink`, `--dim`, `--rule`, `--wash`, `--mark` | Light and dark in one `light-dark()` pair each. |

Three files are seen without that stylesheet and repeat some of it: `assets/feed.css`
the paper, ink and dim colours, `assets/favicon.svg` the paper and ink, and
`assets/giscus.css`, the theme of the comments, all but `--mark`, and the fonts. `just test`
fails when they or the `@supports` block differ from `site.css`. `giscus.css` also has the
type sizes and line heights, for a wide window and for a phone, which nothing compares. `feed.css` also
has a type size, line height and width of its own, which nothing compares.

Print uses the wide layout. The title and the section labels share one rule,
which holds their selected and printed forms too.

## Extending

| To add | Edit |
|---|---|
| a callout kind | one word in `calloutLabels`, `internal/markdown/callouts.go` |
| a key or palette command | one entry in `actions`, `assets/keys.js`, and the table under [Keys](#keys) |
| a front-matter key | the field in `internal/content/post.go`, the field on `Post` in `internal/blog/post.go`, and where it shows, usually `templates/post.html` |
| a mark for maths | the class in `assets/math.css`; its colour name in `internal/mathml/refine.go`; its [Typst](#typst-maths-optional) helper |
| a navigation link | one line in `navigation`, `internal/pages/composer.go` |

Run `just dev` again after changing Go code, and run `just check`.

## Deploying

Publish `dist/`; it needs no server configuration beyond the `_redirects` and
`_headers` it contains.

- **Netlify** publishes every push to `main`. `netlify.toml` holds the settings:
  it vets, tests and builds, and a failure leaves the last good deploy live.
  The command there runs
  the same checks as `just check`, spelled differently because Netlify has no `just`.
- **GitHub Actions** (`.github/workflows/ci.yml`) runs `just check` on Linux for
  every push and pull request.
- Any other static host works the same way: build command
  `go run ./cmd/site build`, output directory `dist`, Go 1.25 or newer.
- `_headers` has seven rules however many posts there are (Cloudflare reads at
  most 100). Two let giscus.app load the comments theme and the fonts. Three serve `/cv.txt`, `/writing/*.md` and
  `/projects/*.md` as UTF-8 text.
- Scheduled posts appear when a build runs, so schedule a daily one. "Today" is the
  day in the `timezone` of `content/site.yaml`, whatever the clock of the host is set
  to. The program carries its own copy of the time zones for hosts without one, which
  adds 0.4 MB to it and nothing to the site.

`former_cvs` in `content/site.yaml` lists addresses the CV used to have. If
`cv.yaml` still links to one, the web page leaves it out, and the PDF and
`cv.txt` print the address of `/cv/` instead.

Comments are giscus threads in the discussions of `terbed/devblog`; the ids are in
`content/site.yaml`. A post's thread is named by the first of its `aliases`, or by
its own path without the outer slashes, and only an exact name matches. Keep the
first alias of a post that has comments.

Their look is `assets/giscus.css`, which giscus loads into its own page from the
address the site is read at, so deploy previews use their own copy. If it cannot
load, the thread appears unstyled but readable. That is what `just dev` shows in
Chrome, which keeps public sites such as giscus.app away from `127.0.0.1`.

**Newsletter.** In EmailOctopus open the form, choose to embed it and take the HTML:
paste the `action` of its `<form>` into `newsletter.action` in `content/site.yaml`,
and the `name` of its hidden text field, the honeypot, into `honeypot_field`. Check
that `email_field` is the `name` of its email field. While `action` is empty there
is no form; the build adds the form's host to the Content-Security-Policy.

## Known gaps

- The newsletter form has never run against the real service.
- Long posts exceed 70 KB of uncompressed HTML, CSS and JS, those with maths most:
  MathML is verbose. The two longest are about 135 KB and 181 KB, of which 44 KB are
  CSS and JS. Their HTML compresses to about 15 KB and 19 KB.
- The feed is styled with CSS rather than XSLT, which browsers are retiring, so
  addresses shown in it are not clickable.
- The layout was checked in Chrome, Safari 27 and Firefox 151 on a Mac, at desktop
  width and in a 390 px frame, and in Mobile Safari on an iOS 17.2 simulator; not on
  a physical phone, and not on iOS 18. Firefox shows no scroll percentage in the
  status line.
- Browsers from before mid-2024, which lack `light-dark()`, get the light theme only
  and no theme switch. Safari before 26 lets a tall inline formula widen its line.
- Chrome leaves a little too much room after a square root.

## Licence

- **The program** is under the [MIT licence](LICENSE).
- **The writing**, my own text and figures in `content/`, is under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
  [`content/LICENSE.md`](content/LICENSE.md) says how to give credit and what is
  left out: material by others, such as the collected questions in
  `quantitative-proficiency-test-1.md`, and `cv.yaml` and `site.yaml`. The name
  and address that posts, projects and the feed show are `licence` in
  `content/site.yaml`.
- **The fonts**, IBM Plex, are under the SIL Open Font License 1.1, with its text
  beside them in `assets/fonts/` and `internal/cvpdf/fonts/`. All are unmodified but
  `assets/fonts/maths-common.woff2`, a subset of IBM Plex Math under another name,
  as that licence requires.
