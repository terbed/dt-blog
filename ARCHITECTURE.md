# How the site works

What [README.md](README.md) leaves out: how the program is put together, what it
depends on, and the reasons behind the design.

## Architecture

```
cmd/site ── wires ──▶ generator ──▶ content ▸ markdown ▸ pages ▸ feed, search, hosting ▸ links
                      preview, lsp ─▶ generator.Output, served from memory
```

| Package | Responsibility | Depends on |
|---|---|---|
| `blog` | Posts, tags, sections, dates, visibility | – |
| `cv` | The CV, months and periods | – |
| `citation` | References and their labels | – |
| `cli` | Arguments, commands and exit codes | `blog`; an interface for the commands |
| `browser` | Opens the browser without waiting for it | the `open` or `xdg-open` command |
| `timeline` | Orders and words the CV's entries, for HTML, text and PDF alike | `cv` |
| `content` | Reads and validates everything in `content/`, and cuts private comments | `blog`, `cv`, `citation`, `bibtex`, `markdown`, `typography`, YAML |
| `typography` | Quotes, dashes and ellipses, in Markdown and in plain text | goldmark |
| `bibtex` | BibTeX parser | `citation` |
| `markdown` | Markdown to HTML, headings, search passages, where code is | `blog`, `citation`, goldmark; `typography`; interfaces for maths, code, media and references, whose types come from `mathml`, `highlight`, `media` |
| `latex` | LaTeX to MathML | `mathml`, treeblood |
| `mathml` | Corrects MathML for this site: marks, spacing, line breaks; sets plain numbers as text; writes a formula on one line for search | – |
| `typst` | Optional: Typst to MathML, cached | `markdown`, `mathml`, the `typst` command |
| `highlight` | Code to spans that name what each token is | chroma |
| `media` | Image sizes, SVG markup, paper detection | an `fs.FS` |
| `outline` | Table of contents as a tree | `markdown` |
| `pages` | View models and templates | `blog`, `cv`, `markdown`, `outline`, `timeline` |
| `assets` | Fingerprinted names | an `fs.FS` |
| `feed`, `hosting` | RSS; redirects, headers, sitemap, robots | `blog` |
| `search` | The search index | `blog`, `markdown` |
| `links` | Checks every link and anchor of the finished site | – |
| `cvtext` | `/cv.txt` | `cv`, `timeline` |
| `pagination` | Divides blocks of any kind between pages | – |
| `cvpdf` | The CV as a PDF | `cv`, `timeline`, `pagination`, fpdf |
| `cvarchive` | Checks that the tracked PDF is current | `cv`; an interface for the PDF |
| `palette` | The CV's PDF, posts, projects and tags in the command palette | `blog`, `cv` |
| `generator` | Runs the above and returns the site as a map of files | `assets`, `blog`, `citation`, `content`, `cv`, `feed`, `hosting`, `links`, `markdown`, `media`, `pages`, `palette`, `search`, `timeline`; interfaces for content, maths, Typst, code, CV, clock |
| `output` | Writes `dist/` beside the old one and puts it in its place when complete, creates new files | the disk |
| `scaffold` | Creates drafts | `blog`; an output interface, a clock |
| `writing` | `just write`: which post is meant, then preview, browser and editor | `blog`; interfaces for drafts, preview, browser, editor |
| `publishing` | `just publish`: rewrites a draft, has it checked, puts it back if that fails | `blog`, `content`; interfaces for the files, clock, Typst refresh, check |
| `gate` | Runs `just check` and picks out what went wrong | the `just` command |
| `preview` | Watcher, server, live reload, editor registry and client | `blog`, `generator.Output`; a generator interface |
| `control` | Which preview runs where: claims a port, replaces an outdated preview, stops one, names what holds a port | `preview.Identity`; interfaces for the state file and the system's processes |
| `processes` | Names the program on a port | `control.Process`; the `lsof` and `ps` commands |
| `lsp` | The language server | `preview` types; a preview interface |

`templates/`, `assets/` and `content/` are read from disk, so the preview picks
up changes to all three.

A folder has one preview. `.preview/port` records its port, and is believed only
if the preview there answers with this folder. It also answers with a hash of its
own program, so `just dev` knows when the code has changed.

An interrupt or `kill` cancels the context that every command receives: a build
stops with `dist/` as it was, and a running Typst is stopped too.

**Private comments** are found with the site's own Markdown parser, never by
guessing at backticks. After each cut the text is parsed again, since what a
comment holds can change what follows it, and the build fails on anything that
still looks like one outside code (`internal/content/comments.go`). A comment
inside a code span or a closed fence is code, and stays. Each post is also
published as its `.md`, with the front matter and its `#` comments, and an SVG
file is published as it is.

**Ids** that the site makes contain a dot (`site.comments`, `note.1`,
`ref.Nash50`). A heading's id never does, so any heading is allowed.

## Extending

| To add | Edit |
|---|---|
| a callout kind | one word in `calloutLabels`, `internal/markdown/callouts.go` |
| a key or palette command | one entry in `actions`, `assets/keys.js` |
| a front-matter key | the field in `internal/content/post.go`, the field on `Post` in `internal/blog/post.go`, and where it shows, usually `templates/post.html` |
| a mark for maths | the class in `assets/math.css`; its colour name in `internal/mathml/refine.go`; its Typst helper |
| a kind of code token | its letter in `classOf`, `internal/highlight/highlighter.go`, and its rule under `.code` in `assets/site.css` |
| a navigation link | one line in `navigation`, `internal/pages/composer.go` |

Keys and commands are one list. An entry with `keys` is bound and shows under
`?`, or under `g` if its keys start with `g `; every entry without `keyOnly` is
in the palette, with the posts and tags that `/palette.json` adds. `space` is
not bound, because readers page through long posts with it.

## CV

Experience and Education are timelines: one line, one dot per entry, ordered by
end date (`internal/timeline`). The line stops at the last dot. The web page,
`cv.txt` and the PDF each draw it from the same entries. It is dashed except in
`cv.txt`: Consolas and Courier New have no dashed box-drawing characters.

The PDF turns its page only between entries, and a heading travels with its first
entry (`internal/pagination`). Only an entry taller than a page is split.

## Design

One drawing at one size; widths are whole columns and heights are whole lines.
Margin notes, captions and tables are one step smaller, and on a phone so is
code. Hierarchy comes from weight, rules, dimming, space and inverse video,
never from size or colour. **Inverse video marks a label or a choice**: the
site's name, the title (a bar as wide as the page), a section heading (as wide
as its words), a mode other than the normal one, and whatever you point at,
select or filter by. What a search matched takes the grey of a highlighted code
line. The current page is bold in the navigation, so a listing has no heading of
its own: it opens with its entries, and its count and the tags that filter it
follow.

- **72 columns** is the measure of code, tables, equations and figures: the
  width of RFC text and of a wrapped commit message. **Prose stops at 66**, which
  is easier to read in a face this wide. On wide windows a 32-column margin holds
  the table of contents (drawn as a `tree`), sidenotes, tags and CV dates.
- **IBM Plex Mono** was chosen over JetBrains Mono, Commit Mono and iA Writer
  Mono after setting the same paragraphs of the moving-average post in each. Its
  slab serifs fill the holes monospacing leaves around `i`, `l` and `r`, so
  lines read as words, and it has a true italic.
- **Sentences are set in iA Writer Duo**, the same drawing with a cell and a
  half for `m`, `w`, `M` and `W`: paragraphs, lists, quotations, callouts,
  captions and margin notes in the body of a post or page. Whatever the
  generator writes, whatever aligns and whatever is typed literally stays in the
  mono: navigation, labels, headings, metadata, the contents tree, list markers,
  citations, code, tables, references, the status line, the home page and the
  CV. The grid is measured in the mono. The three rules above `.prose > h4` in
  `assets/site.css` say which is which, and `--duo` names the face. It was
  compared on the same pages with Plex Mono alone, JetBrains Mono, iA Writer
  Quattro, IBM Plex Sans and IBM Plex Serif, and changes the look least.
- **Sentences are tuned in three places**, all in those rules. Their word
  space is half an em, not the cell's 0.6: words sit closer to each other and to
  the formulas between them, whose own spaces are narrower still, and a line
  holds as many characters as it did in the mono. Bold is weight
  550 of Duo's variable font: its bold, 700, shouted in essays that embolden one
  word in fourteen, and 550 still reads as bold on a phone. Inside a heading or
  a table the mono has no 550 and the browser takes its semibold. The regular
  weight stays 400 and the browser's own smoothing is left alone: Chrome on a
  Mac then draws text with about a sixth more ink, which the thin strokes of the
  maths need.
- **Space says how large a break is**: three lines before a section, two before
  a subsection, one before a paragraph, half a line between a figure and its
  caption. Running text starts on the line under a subsection heading; an
  equation, a figure or a listing keeps its line of space there. The level
  under a subsection is semibold italic.
- **Formulas are set in Concrete Math**, at 1.1 times the size of the text. It
  is Knuth's Computer Modern with strokes of nearly one thickness, made for the
  book Concrete Mathematics, and the sentences are drawn the same way. At that
  size its stems weigh what the text's do, its lowercase stands a little lower
  than the text's and its digits a little taller. It was compared on the same
  pages with IBM Plex Math, New Computer Modern, Latin Modern, STIX Two,
  Libertinus, TeX Gyre Pagella, Euler and Fira.
- **LaTeX and Typst reach the page as the same MathML**, repaired where a
  browser would set it badly. A prime is a superscript, because maths fonts draw
  it large and low and raise a smaller one there. Signs and relations close up
  in an index, a power or a limit, and a slash takes no space, as in TeX. The
  accent of one letter is a mark with a width of its own, since Chrome sets a
  combining mark beside its letter; over several letters a hat or an arrow
  stretches, a bar is a rule drawn by the stylesheet, and a tilde stays small.
  Chrome also sets a bar or a hat on its letter, in every font tried, so the
  letter under an accent is padded above. The repairs are in `internal/mathml`,
  and what only Typst needs is in `internal/typst/adapt.go`.
- **A display equation is centred on the text column**, numbered or not, so
  every one has the same centre. Its number stands in the six columns between
  the text and the block measure. An equation wider than the column starts at
  its left edge and scrolls. On a phone the number takes the line under the
  equation, which keeps the whole width and the one centre.
- **Colour appears only inside code blocks**, where it tells kinds of token
  apart: keywords, the names a block declares, what the language provides,
  strings, and numbers with constants. The five hues share one lightness, and
  each is at least 5:1 against the block's ground and against a highlighted
  line, in both themes. Comments stay grey and italic and definitions semibold,
  so a block reads without colour too. Sentences, links, labels and maths stay
  black and white, and comment reactions keep the colours GitHub gives them.
- **A code block offers its text**: `copy` appears at the end of its first line
  while the pointer or the keyboard is in the block, and always on a touch
  screen. The status line says how many lines were taken. Without scripts, or
  where the browser has no clipboard, there is no control.
- **Every block is a whole number of lines tall**, equations and figures
  included: `calc-size()` rounds them. Safari and Firefox do not have it yet,
  as far as I know, and show the same page with each equation and figure at its
  natural height, so the lines after one no longer fall on the page's grid.
  With the declaration removed in Chrome nothing overlapped, was clipped or was
  distorted, at 1440 and 390 px.
- `\color` has no colour here. Each named colour maps to a mark: orange is the
  grey of highlighted code lines; teal, violet, olive and red are a solid,
  dashed, dotted and double underline. An unknown colour stops the build. The
  table is in `internal/mathml/refine.go`. Inverse video was tried for orange and
  dropped: inside a matrix it was louder than the result.
- A list with fractions in it is set with a line between its items.
- **The look is declared once**, in `:root` of `assets/site.css`: type size and
  line height, the measures, the margin column, six page colours and five code
  colours, each a `light-dark()` pair. Phones and print set their own size. The
  light colours are repeated under `@supports not` for browsers without
  `light-dark()`, and the page colours in three files that are seen without the
  stylesheet: `assets/feed.css`, `assets/favicon.svg` and `assets/giscus.css`,
  the theme of the comments. `just test` fails when any of them differs.
- Plots on white paper (all four corners white) turn dark in the dark theme and
  keep their hues, through a colour matrix in `templates/post.html`. Photographs
  are left alone.

## Dependencies

| Module | Why |
|---|---|
| `github.com/yuin/goldmark` | Markdown with an extensible syntax tree |
| `github.com/alecthomas/chroma/v2` | Lexers for code |
| `github.com/wyatt915/treeblood` | LaTeX to MathML in Go |
| `go.yaml.in/yaml/v3` | Front matter, with line numbers |
| `codeberg.org/go-pdf/fpdf` | The maintained successor of gofpdf: embeds TrueType fonts, links and metadata, pure Go. It brings barcode and PDF-import modules into `go.sum` that are never compiled in. |

Tests use the standard library only. The program also embeds Go's `time/tzdata`
(0.4 MB), so that `timezone` in `content/site.yaml` works on a host without a time
zone database.

| Maintainer's tool | Why |
|---|---|
| `uv`, which fetches `fonttools` 4.69.1 and `brotli` 1.2.1 | `just mathfont`, and once to compress Duo's two files. Without it nothing changes: builds, tests and hosts never run it, and the complete font covers what the cut one lacks. |

## Fonts

SIL OFL 1.1, from
[github.com/IBM/plex](https://github.com/IBM/plex),
[github.com/iaolo/iA-Fonts](https://github.com/iaolo/iA-Fonts) and
[ctan.org/pkg/concmath-otf](https://ctan.org/pkg/concmath-otf), licences beside
them. `P` is `https://raw.githubusercontent.com/IBM/plex/master/packages` and `A`
is `https://raw.githubusercontent.com/iaolo/iA-Fonts/master`.

| Files | Source |
|---|---|
| `assets/fonts/IBMPlexMono-{Regular,SemiBold}-{Latin1,Latin2,Pi}.woff2`, `…-{Italic,SemiBoldItalic}-{Latin1,Latin2}.woff2` | `P/plex-mono/fonts/split/woff2/` (same names) |
| `assets/fonts/iAWriterDuoV.woff2`, `iAWriterDuoV-Italic.woff2` | `A/iA Writer Duo/Variable/` (same names, `.ttf`), each compressed by `fonttools ttLib.woff2 compress`: outlines, names and every other table are as published, and only the digital signature, which WOFF2 cannot carry, is gone |
| `assets/fonts/Concrete-Math.otf` | the concmath-otf package, version 0.25 (same name) |
| `assets/fonts/maths-common.woff2` | cut by `just mathfont` from the file above, which is the unmodified original. The licence reserves the name "Concrete Math", so neither this file nor its CSS family, `Maths`, uses it. |
| `internal/cvpdf/fonts/IBMPlexMono-{Regular,SemiBold}.ttf` | `P/plex-mono/fonts/complete/ttf/` |

The Plex and Concrete files are unmodified but for `maths-common.woff2`. Latin2
covers Latin Extended-A, Pi the box-drawing characters. Duo's two files hold
every weight from 400 to 700 and are whole, 51 and 50 KB; only a post, a project
or the about page fetches them, the upright one ahead of the text. Of the Plex
files the browser fetches only the ranges a page uses, and maths only on pages
with maths: the common characters in 49 KB, and the complete font (228 KB) as
well if a formula has a character outside the `unicode-range` in
`assets/math.css`. Checked in Chrome with ℚ. `assets/fonts/.maths-common.inputs`
is a hash of that list and the original font, and `just test` fails when either
has changed since the cut.

## Hosting

- `_headers` has seven rules however many posts there are (Cloudflare reads at
  most 100). Two let giscus.app load the comments theme and the fonts; three
  serve `/cv.txt`, `/writing/*.md` and `/projects/*.md` as UTF-8 text.
- "Today" is the day in the `timezone` of `content/site.yaml`, whatever the
  clock of the host is set to.
- A post's comment thread is named by the first of its `aliases`, or by its own
  path without the outer slashes, and only an exact name matches. Keep the first
  alias of a post that has comments.
- giscus loads `assets/giscus.css` into its own page from the address the site
  is read at, so deploy previews use their own copy. If it cannot load, the
  thread is unstyled but readable. That is what the preview shows in Chrome,
  which keeps public sites such as giscus.app away from `127.0.0.1`.
- The build adds the host of the newsletter form to the Content-Security-Policy.

## Typst maths

`just typst` alone writes `typst-math.json`. `just build` only reads it, and
`just test` fails when it does not match the content exactly.

- `marked` `solid` `dashed` `dotted` `double` `dim` are the marks that LaTeX
  posts reach through `\color`, and `#tag("1.3")` numbers a display formula.
  `overline` and `underline` are the site's too, because Typst leaves its own
  out of the MathML. Typst's own colours stop the build. A new mark is a line in
  `internal/typst/helpers.typ`, its assertion in `helpers_test.go` and its `.m-`
  rule in `assets/math.css`.
- The preview says when the installed Typst is not the version the file was made
  with (0.15.1). Run `just typst` and review the diff and the specimen post.
- Not matched to LaTeX: delimiters grow only around fractions, matrices and the
  like, where LaTeX obeys `\left`; sub- and superscripts are set tighter; `:=`
  is one character; `mat(align: …)` is ignored; a number is always centred on
  its block; a long inline formula finds fewer places to break on a phone.

## Removing Typst

Delete `internal/typst`, `cmd/site/typst.go`, `typst-math.json`, the `typst`
recipe and the Typst posts, then follow the compiler: `newTypesetter`,
`RefreshTypst` and `printTypstNotice` in `cmd/site`; `Typesetter`,
`TypstFormulas` and the `typst` arguments in `internal/generator`; `Typst` in
`internal/markdown/renderer.go`, and `formulas.go` beside it; `TypstCache` and
`RefreshTypst` in `internal/publishing`; `Notation` in
`internal/blog` and `internal/content`.

## Known gaps

- The newsletter form has never run against the real service.
- Long posts exceed 70 KB of uncompressed HTML, CSS and JS, those with maths
  most: MathML is verbose. The two longest are about 141 KB and 186 KB, of which
  49 KB are CSS and JS; their HTML compresses to about 15 KB and 19 KB.
- The feed is styled with CSS rather than XSLT, which browsers are retiring, so
  addresses shown in it are not clickable.
- The layout was checked in Chrome, Safari 27 and Firefox 151 on a Mac, at
  desktop width and in a 390 px frame, and in Mobile Safari on an iOS 17.2
  simulator; not on a physical phone, and not on iOS 18. Firefox shows no scroll
  percentage in the status line.
- Sentences in Duo, the colours of code, the copy control, the space around
  headings and captions, and equation numbers that move to their own line on a
  phone were checked in Chrome only, at 1440 and 390 px, light and dark.
- Browsers from before mid-2024, which lack `light-dark()`, get the light theme
  only and no theme switch. Safari before 26 lets a tall inline formula widen
  its line.
- Chrome leaves a little too much room after a square root.
