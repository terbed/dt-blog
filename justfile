set positional-arguments

export CGO_ENABLED := "0"

# List the recipes.
default:
    @just --list

# Preview everything, drafts included, reloading and following the file you save.
[no-exit-message]
dev *args: _compile
    @exec .preview/site dev "$@"

# Start a draft and print its path: hx $(just new "Post title"), or: just new "Title" project
new title kind="post":
    @go run ./cmd/site new -kind "$2" -- "$1"

# Write the public site to dist/, without drafts and future posts.
build:
    @go run ./cmd/site build

# Regenerate the CV PDF from content/cv.yaml.
cv:
    @go run ./cmd/site cv

# Regenerate typst-math.json from every Typst formula in content/.
typst:
    @go run ./cmd/site typst

# Cut the maths font to the characters that assets/math.css lists. Needs uv.
mathfont:
    #!/usr/bin/env bash
    set -euo pipefail
    characters="$(sed -n 's/^ *unicode-range: \(.*\);$/\1/p' assets/math.css)"
    uv run --no-project --with fonttools==4.69.1 --with brotli==1.2.1 pyftsubset assets/fonts/IBMPlexMath-Regular.woff2 \
        --unicodes="$characters" \
        --layout-features=ssty,dtls,flac,ccmp,kern,mark,mkmk --name-IDs=0,13,14 --drop-tables+=meta \
        --flavor=woff2 --output-file=assets/fonts/maths-common.woff2
    { printf '%s' "$characters"; cat assets/fonts/IBMPlexMath-Regular.woff2; } | shasum -a 256 | cut -c1-64 > assets/fonts/.maths-common.inputs

# Run every test.
test:
    @go test ./...

# Check formatting and vet the code.
lint:
    @test -z "$(gofmt -l cmd internal)" || { gofmt -l cmd internal; exit 1; }
    @go vet ./...

# The language server that links Helix to the preview; the editor starts it.
lsp: _compile
    @exec .preview/site lsp

_compile:
    @go build -o .preview/site ./cmd/site
