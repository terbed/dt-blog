package cv_test

import (
	"testing"

	"terbe.dev/site/internal/cv"
)

func TestFormerAddressesOfTheCV(t *testing.T) {
	resume := cv.CV{Links: []cv.Link{{Label: "github", URL: "https://github.com/x"}, {Label: "old", URL: "https://old.dev/resume"}}}
	former := []string{"https://old.dev/resume"}

	t.Run("are dropped without a replacement", func(t *testing.T) {
		if links := resume.ReplacingLinks(former).Links; len(links) != 1 || links[0].Label != "github" {
			t.Errorf("got %+v", links)
		}
	})
	t.Run("give way to the current one", func(t *testing.T) {
		links := resume.ReplacingLinks(former, cv.Link{Label: "new", URL: "https://new.dev/cv/"}).Links
		if len(links) != 2 || links[1].Label != "new" {
			t.Errorf("got %+v", links)
		}
	})
	t.Run("stay in the CV they came from", func(t *testing.T) {
		if len(resume.Links) != 2 || resume.Links[1].Label != "old" {
			t.Errorf("got %+v", resume.Links)
		}
	})
}
