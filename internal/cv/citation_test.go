package cv_test

import (
	"testing"

	"terbe.dev/site/internal/cv"
)

func TestPublicationVenue(t *testing.T) {
	paper := cv.Publication{Journal: "Optics Letters", Volume: "46", Issue: "22", Pages: "5567–5570", DOI: "10.1/x"}
	if paper.Venue() != "Optics Letters 46(22), 5567–5570" {
		t.Errorf("got %q", paper.Venue())
	}
	if paper.Link().URL != "https://doi.org/10.1/x" {
		t.Errorf("got %q", paper.Link().URL)
	}
}

func TestTalkSource(t *testing.T) {
	t.Run("prefers the DOI", func(t *testing.T) {
		if got := (cv.Talk{DOI: "10.1/x", Link: cv.Link{Label: "other"}}).Source().Label; got != "doi:10.1/x" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("shows a link without its scheme", func(t *testing.T) {
		talk := cv.Talk{Link: cv.Link{Label: "https://bit.ly/sfn/", URL: "https://example.com/long"}}
		if got := talk.Source(); got.Label != "bit.ly/sfn" || got.URL != "https://example.com/long" {
			t.Errorf("got %+v", got)
		}
	})
}

func TestABylineBreaksOnlyBetweenAuthors(t *testing.T) {
	paper := cv.Publication{Authors: []string{"D. Terbe", "Á. Zarándy"}}
	if got := paper.Byline(); got != "D.\u00a0Terbe, Á.\u00a0Zarándy" {
		t.Errorf("got %q", got)
	}
}
