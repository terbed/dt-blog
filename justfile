set positional-arguments

export CGO_ENABLED := "0"

[private]
default:
    @just --list --unsorted

# Start a post, or reopen one by its slug, with preview, browser and editor: just write "Post title"
[no-exit-message]
write title kind="post": _compile
    @exec .preview/site write -kind "$2" -- "$1"

# Preview drafts with live reload; safe to repeat
[no-exit-message]
dev *args: _compile
    @exec .preview/site dev "$@"

# Stop this folder's preview, whatever started it
[no-exit-message]
down *args: _compile
    @exec .preview/site down "$@"

# Date a draft today, check everything and name the files to commit: just publish post-title
[no-exit-message]
publish slug: _compile
    @exec .preview/site publish -- "$1"

# Run lint, test and build, the gate that every deploy passes
check: lint test build

# Only create a draft and print its path, for scripts: hx $(just new "Post title")
new title kind="post":
    @go run ./cmd/site new -kind "$2" -- "$1"

# Write the public site to dist/, without drafts and future posts
build:
    @go run ./cmd/site build

# Run every test
test:
    @go test ./...

# Check formatting and vet the code
lint:
    @test -z "$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
    @go vet ./...

# Regenerate typst-math.json from the Typst formulas in content/
typst:
    @go run ./cmd/site typst

# Regenerate the CV PDF from content/cv.yaml
cv:
    @go run ./cmd/site cv

# Cut the maths font to the characters in assets/math.css; needs uv
mathfont:
    #!/usr/bin/env bash
    set -euo pipefail
    characters="$(sed -n 's/^ *unicode-range: \(.*\);$/\1/p' assets/math.css)"
    uv run --no-project --with fonttools==4.69.1 --with brotli==1.2.1 pyftsubset assets/fonts/IBMPlexMath-Regular.woff2 \
        --unicodes="$characters" \
        --layout-features=ssty,dtls,flac,ccmp,kern,mark,mkmk --name-IDs=0,13,14 --drop-tables+=meta \
        --flavor=woff2 --output-file=assets/fonts/maths-common.woff2
    { printf '%s' "$characters"; cat assets/fonts/IBMPlexMath-Regular.woff2; } | shasum -a 256 | cut -c1-64 > assets/fonts/.maths-common.inputs

# Link Helix to the preview; the editor starts this itself
lsp: _compile
    @exec .preview/site lsp

_compile:
    @go build -buildvcs=false -o .preview/site ./cmd/site
