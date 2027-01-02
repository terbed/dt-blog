package assets_test

import (
	"regexp"
	"testing"
)

func TestTheIndexOfANoteIsAsWideAsItsBrackets(t *testing.T) {
	rule := regexp.MustCompile(`(?m)^button\.note-link \{[^}]*hanging-punctuation: none;`)
	if !rule.Match(read(t, "site.css")) {
		t.Error("assets/site.css lets Safari hang the brackets of button.note-link over the words beside it")
	}
}
