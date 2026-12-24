package typography_test

import (
	"testing"

	"terbe.dev/site/internal/typography"
)

func assertSmartened(t *testing.T, plain, want string) {
	t.Helper()
	if got := typography.Smarten(plain); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPlainTextGetsTheMarksOfAPost(t *testing.T) {
	assertSmartened(t, `"It's" 48--49 --- done...`, "“It’s” 48–49 — done…")
}

func TestNothingElseIsReadAsMarkdown(t *testing.T) {
	assertSmartened(t, `1. A *b* & <c> \_d_ &amp; [e](f)`, `1. A *b* & <c> \_d_ &amp; [e](f)`)
	assertSmartened(t, "# Not a heading", "# Not a heading")
	assertSmartened(t, "", "")
}
