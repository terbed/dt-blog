package assets_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/assets"
)

func TestAssetsAreNamedAfterTheirContent(t *testing.T) {
	first := load(t, "a { color: red }")
	second := load(t, "a { color: blue }")
	if url(t, first, "site.css") == url(t, second, "site.css") {
		t.Error("different stylesheets share a name")
	}
	if url(t, first, "site.css") != url(t, load(t, "a { color: red }"), "site.css") {
		t.Error("equal stylesheets have different names")
	}
}

func TestStylesheetsPointAtFingerprintedFonts(t *testing.T) {
	bundle := load(t, `@font-face { src: url("fonts/mono.woff2") }`)
	stylesheet := string(bundle.Files()[url(t, bundle, "site.css")])
	if !strings.Contains(stylesheet, `url("`+url(t, bundle, "fonts/mono.woff2")+`")`) {
		t.Errorf("got %s", stylesheet)
	}
}

func TestAStylesheetCannotNameAMissingFile(t *testing.T) {
	_, err := assets.Load(fstest.MapFS{"site.css": {Data: []byte(`a { src: url("gone.woff2") }`)}})
	if err == nil || !strings.Contains(err.Error(), "assets/site.css") {
		t.Errorf("got %v", err)
	}
}

func load(t *testing.T, css string) *assets.Bundle {
	t.Helper()
	bundle, err := assets.Load(fstest.MapFS{"site.css": {Data: []byte(css)}, "fonts/mono.woff2": {Data: []byte("font")}})
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

func url(t *testing.T, bundle *assets.Bundle, name string) string {
	t.Helper()
	url, err := bundle.URL(name)
	if err != nil {
		t.Fatal(err)
	}
	return url
}

func TestReferencesIntoThePageAreLeftAlone(t *testing.T) {
	bundle := load(t, `.paper { filter: url("#dark-paper") }`)
	if got := string(bundle.Files()[url(t, bundle, "site.css")]); got != `.paper { filter: url("#dark-paper") }` {
		t.Errorf("got %s", got)
	}
}
