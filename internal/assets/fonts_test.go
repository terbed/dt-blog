package assets_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../assets/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestTheMathsFontIsCutToTheListInTheStylesheet(t *testing.T) {
	lists := regexp.MustCompile(`(?m)^ *unicode-range: (.*);$`).FindAllSubmatch(read(t, "math.css"), -1)
	if len(lists) != 1 {
		t.Fatalf("assets/math.css has %d unicode-range lines, and just mathfont expects one", len(lists))
	}
	inputs := sha256.Sum256(append(lists[0][1], read(t, "fonts/IBMPlexMath-Regular.woff2")...))
	if recorded := strings.TrimSpace(string(read(t, "fonts/.maths-common.inputs"))); recorded != hex.EncodeToString(inputs[:]) {
		t.Error("assets/fonts/maths-common.woff2 was cut from another character list or font; run `just mathfont`")
	}
}

func TestTheCommentsLoadTheFontsOfThePage(t *testing.T) {
	const theirs = "/* The fonts, repeated from site.css; a test compares them */\n\n"
	_, faces, found := strings.Cut(string(read(t, "giscus.css")), theirs)
	if !found || faces == "" || !strings.HasPrefix(string(read(t, "site.css")[strings.Index(string(read(t, "site.css")), "@font-face"):]), faces) {
		t.Error("the @font-face rules of assets/giscus.css are not the first ones of assets/site.css")
	}
}
