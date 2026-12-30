package assets_test

import (
	"regexp"
	"strings"
	"testing"
)

func pageColour(t *testing.T, name string) (light, dark string) {
	t.Helper()
	pair := regexp.MustCompile(`(?m)^  --` + name + `: light-dark\((#\w+), (#\w+)\);$`).FindSubmatch(read(t, "site.css"))
	if pair == nil {
		t.Fatalf("assets/site.css has no --%s", name)
	}
	return string(pair[1]), string(pair[2])
}

func assertRepeats(t *testing.T, name, want string) {
	t.Helper()
	if !strings.Contains(string(read(t, name)), want) {
		t.Errorf("assets/%s does not repeat the colours of assets/site.css: no %s", name, want)
	}
}

func TestTheFeedAndTheIconRepeatThePageColours(t *testing.T) {
	paper, darkPaper := pageColour(t, "paper")
	ink, darkInk := pageColour(t, "ink")
	dim, darkDim := pageColour(t, "dim")

	assertRepeats(t, "feed.css", "background: "+paper+"; color: "+ink+";")
	assertRepeats(t, "feed.css", "item > link { display: block; color: "+dim+"; }")
	assertRepeats(t, "feed.css", "white-space: pre-line; color: "+dim+"; }")
	assertRepeats(t, "feed.css", "rss { background: "+darkPaper+"; color: "+darkInk+"; }")
	assertRepeats(t, "feed.css", "channel > description::after { color: "+darkDim+"; }")

	assertRepeats(t, "favicon.svg", "<style>.b{fill:"+ink+"}.t{fill:"+paper+"}")
	assertRepeats(t, "favicon.svg", "{.b{fill:"+darkInk+"}.t{fill:"+darkPaper+"}}")
}

func TestBrowsersWithoutLightDarkGetTheLightColours(t *testing.T) {
	paper, _ := pageColour(t, "paper")
	ink, _ := pageColour(t, "ink")
	dim, _ := pageColour(t, "dim")
	rule, _ := pageColour(t, "rule")
	wash, _ := pageColour(t, "wash")
	mark, _ := pageColour(t, "mark")

	assertRepeats(t, "site.css", ":root { color-scheme: light; --paper: "+paper+"; --ink: "+ink+"; --dim: "+dim+"; --rule: "+rule+"; --wash: "+wash+"; --mark: "+mark+"; }")
}

func TestBrowsersWithoutLightDarkGetTheLightCodeColours(t *testing.T) {
	keyword, _ := pageColour(t, "code-keyword")
	name, _ := pageColour(t, "code-name")
	builtin, _ := pageColour(t, "code-builtin")
	text, _ := pageColour(t, "code-string")
	number, _ := pageColour(t, "code-number")

	assertRepeats(t, "site.css", ":root { --code-keyword: "+keyword+"; --code-name: "+name+"; --code-builtin: "+builtin+"; --code-string: "+text+"; --code-number: "+number+"; }")
}

func TestTheCommentsRepeatThePageColours(t *testing.T) {
	paper, darkPaper := pageColour(t, "paper")
	ink, darkInk := pageColour(t, "ink")
	dim, darkDim := pageColour(t, "dim")
	rule, darkRule := pageColour(t, "rule")
	wash, darkWash := pageColour(t, "wash")

	assertRepeats(t, "giscus.css", "  --paper: light-dark("+paper+", "+darkPaper+");\n")
	assertRepeats(t, "giscus.css", "  --ink: light-dark("+ink+", "+darkInk+");\n")
	assertRepeats(t, "giscus.css", "  --dim: light-dark("+dim+", "+darkDim+");\n")
	assertRepeats(t, "giscus.css", "  --rule: light-dark("+rule+", "+darkRule+");\n")
	assertRepeats(t, "giscus.css", "  --wash: light-dark("+wash+", "+darkWash+");\n")
	assertRepeats(t, "giscus.css", ":root { color-scheme: light; --paper: "+paper+"; --ink: "+ink+"; --dim: "+dim+"; --rule: "+rule+"; --wash: "+wash+"; }")
}

func TestTheCommentsHaveNoColoursOfTheirOwn(t *testing.T) {
	declared := regexp.MustCompile(`(?m)^.*--(paper|ink|dim|rule|wash): .*$|^@supports not .*$`)
	rest := declared.ReplaceAll(read(t, "giscus.css"), nil)
	if stray := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|\b(rgb|hsl)a?\(`).Find(rest); stray != nil {
		t.Errorf("assets/giscus.css has a colour outside its variables: %s", stray)
	}
}
