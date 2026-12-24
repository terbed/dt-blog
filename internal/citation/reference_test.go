package citation_test

import (
	"testing"

	"terbe.dev/site/internal/citation"
)

func nash(key, year string) citation.Reference {
	return citation.Reference{Key: key, Authors: []citation.Author{{Family: "Nash", Given: "John Forbes"}}, Year: year}
}

func label(t *testing.T, key string, references ...citation.Reference) string {
	t.Helper()
	bibliography, err := citation.NewBibliography(references)
	if err != nil {
		t.Fatal(err)
	}
	_, label, found := bibliography.Find(key)
	if !found {
		t.Fatalf("%s is missing", key)
	}
	return label
}

func TestLabels(t *testing.T) {
	t.Run("join the first author and the year", func(t *testing.T) {
		if got := label(t, "a", nash("a", "1950"), nash("b", "1951")); got != "Nash50" {
			t.Errorf("got %s", got)
		}
	})
	t.Run("gain a letter when they would collide", func(t *testing.T) {
		if got := label(t, "b", nash("b", "1950"), nash("a", "1950")); got != "Nash50b" {
			t.Errorf("got %s", got)
		}
	})
}

func TestDuplicateKeysAreRefused(t *testing.T) {
	if _, err := citation.NewBibliography([]citation.Reference{nash("a", "1950"), nash("a", "1951")}); err == nil {
		t.Error("accepted")
	}
}

func TestReferenceText(t *testing.T) {
	reference := nash("a", "1950")
	reference.Journal, reference.Volume, reference.Number, reference.Pages = "PNAS", "36", "1", "48--49"
	if reference.Byline() != "Nash, J. F." {
		t.Errorf("got %q", reference.Byline())
	}
	if reference.Imprint() != "PNAS 36(1), pp. 48–49, 1950" {
		t.Errorf("got %q", reference.Imprint())
	}
}
