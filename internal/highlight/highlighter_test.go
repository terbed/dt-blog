package highlight_test

import (
	"testing"

	"terbe.dev/site/internal/highlight"
)

func highlighted(t *testing.T, language, source string, marked ...highlight.LineRange) string {
	t.Helper()
	markup, err := highlight.NewHighlighter().Highlight(language, source, marked)
	if err != nil {
		t.Fatal(err)
	}
	return markup
}

func TestHighlightNamesKeywordsDefinitionsBuiltinsNumbersAndComments(t *testing.T) {
	got := highlighted(t, "python", "def area(r: float):\n    return 3.14 * r  # roughly\n")
	want := "<span class=\"k\">def</span> <span class=\"d\">area</span>(r: <span class=\"b\">float</span>):\n" +
		"    <span class=\"k\">return</span> <span class=\"n\">3.14</span> * r  <span class=\"c\"># roughly</span>\n"
	if got != want {
		t.Errorf("got %q", got)
	}
}

func TestWhatAStringInterpolatesIsNotString(t *testing.T) {
	got := highlighted(t, "python", "f\"{r} px\"\n")
	if got != "<span class=\"s\">f</span><span class=\"s\">&#34;</span>{r}<span class=\"s\"> px&#34;</span>\n" {
		t.Errorf("got %q", got)
	}
}

func TestConstantsReadAsNumbers(t *testing.T) {
	if got := highlighted(t, "python", "on = None\n"); got != "on = <span class=\"n\">None</span>\n" {
		t.Errorf("got %q", got)
	}
}

func TestAPythonDocstringIsAComment(t *testing.T) {
	got := highlighted(t, "python", "def area():\n    \"\"\"The area\n    of a disc.\"\"\"\n")
	want := "<span class=\"k\">def</span> <span class=\"d\">area</span>():\n" +
		"    <span class=\"c\">&#34;&#34;&#34;The area</span>\n" +
		"<span class=\"c\">    of a disc.&#34;&#34;&#34;</span>\n"
	if got != want {
		t.Errorf("got %q", got)
	}
}

func TestATripleQuotedValueStaysAString(t *testing.T) {
	got := highlighted(t, "python", "text = \"\"\"kept\"\"\"\n")
	if got != "text = <span class=\"s\">&#34;&#34;&#34;kept&#34;&#34;&#34;</span>\n" {
		t.Errorf("got %q", got)
	}
}

func TestDecoratorsKeysAndAttributesReadAsNames(t *testing.T) {
	if got := highlighted(t, "python", "@cache\n"); got != "<span class=\"a\">@cache</span>\n" {
		t.Errorf("python: got %q", got)
	}
	if got := highlighted(t, "yaml", "epochs: 10\n"); got != "<span class=\"a\">epochs</span>: <span class=\"n\">10</span>\n" {
		t.Errorf("yaml: got %q", got)
	}
	if got := highlighted(t, "rust", "#[derive(Debug)]\n"); got != "<span class=\"a\">#[derive(Debug)]</span>\n" {
		t.Errorf("rust: got %q", got)
	}
}

func TestDocumentationCommentsAreComments(t *testing.T) {
	if got := highlighted(t, "rust", "/// Adds.\n"); got != "<span class=\"c\">/// Adds.</span>\n" {
		t.Errorf("got %q", got)
	}
}

func TestShellVariablesAreMarkedInsideStrings(t *testing.T) {
	got := highlighted(t, "sh", "echo \"$HOME\"\n")
	if got != "<span class=\"b\">echo</span> <span class=\"s\">&#34;</span><span class=\"v\">$HOME</span><span class=\"s\">&#34;</span>\n" {
		t.Errorf("got %q", got)
	}
}

func TestHighlightWrapsRequestedLines(t *testing.T) {
	got := highlighted(t, "", "a\nb\nc\nd\n", highlight.LineRange{First: 2, Last: 3})
	if got != "a\n<mark>b\n</mark><mark>c\n</mark>d\n" {
		t.Errorf("got %q", got)
	}
}

func TestPlainCodeIsOnlyEscaped(t *testing.T) {
	if got := highlighted(t, "", "a < b\n"); got != "a &lt; b\n" {
		t.Errorf("got %q", got)
	}
}

func TestUnknownLanguagesAreErrors(t *testing.T) {
	if _, err := highlight.NewHighlighter().Highlight("pyhton", "x", nil); err == nil {
		t.Error("accepted")
	}
}
