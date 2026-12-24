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

func TestHighlightMarksOnlyWhatMonochromeCanShow(t *testing.T) {
	got := highlighted(t, "python", "return 1 # one\n")
	if got != "<span class=\"k\">return</span> 1 <span class=\"c\"># one</span>\n" {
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
