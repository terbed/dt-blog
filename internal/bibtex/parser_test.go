package bibtex_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/bibtex"
)

func TestParseReadsBracedQuotedAndBareValues(t *testing.T) {
	references, err := bibtex.Parse("r.bib", `
@article{Nash1950,
  title={Equilibrium points in {n}-person
         games},
  author="Nash, John and J. Stuart Hunter",
  year=1950,
}
@book{Xie2016, title={Bookdown}, author={Xie, Yihui}, year={2016}}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(references) != 2 {
		t.Fatalf("got %d references", len(references))
	}
	nash := references[0]
	if nash.Title != "Equilibrium points in n-person games" || nash.Year != "1950" {
		t.Errorf("got %+v", nash)
	}
	if nash.Byline() != "Nash, J.; Hunter, J. S." {
		t.Errorf("got %q", nash.Byline())
	}
}

func TestParseNamesTheLineOfAMistake(t *testing.T) {
	t.Run("a missing field", func(t *testing.T) {
		_, err := bibtex.Parse("r.bib", "\n@book{Xie2016, title={Bookdown}, year={2016}}")
		if err == nil || !strings.HasPrefix(err.Error(), "r.bib:2: ") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("a value that never closes", func(t *testing.T) {
		_, err := bibtex.Parse("r.bib", "@book{Xie2016,\ntitle={Bookdown")
		if err == nil || !strings.HasPrefix(err.Error(), "r.bib:2: ") {
			t.Errorf("got %v", err)
		}
	})
	t.Run("a missing comma", func(t *testing.T) {
		_, err := bibtex.Parse("r.bib", "@book{Xie2016,\ntitle={Bookdown}\nyear=2016}")
		if err == nil || !strings.HasPrefix(err.Error(), "r.bib:3: ") {
			t.Errorf("got %v", err)
		}
	})
}
