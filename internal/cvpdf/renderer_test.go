package cvpdf_test

import (
	"bytes"
	"strings"
	"testing"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/cvpdf"
)

func month(t *testing.T, text string) cv.Month {
	t.Helper()
	month, err := cv.ParseMonth(text)
	if err != nil {
		t.Fatal(err)
	}
	return month
}

func resume(t *testing.T, name string) cv.CV {
	t.Helper()
	return cv.CV{
		Name: name, Headline: "Researcher", Email: "d@e.f",
		Links: []cv.Link{{Label: "github.com/terbed", URL: "https://github.com/terbed"}},
		Experience: []cv.Position{{
			Role: "Developer", Organization: "Institute", Location: "Budapest", Period: cv.Ongoing(month(t, "2017-08")),
			Summary: cv.Text{{Text: "Measures "}, {Text: "pulse", Strong: true}, {Text: " at "}, {Text: "home", URL: "https://example.com"}},
		}},
	}
}

func render(t *testing.T, resume cv.CV) []byte {
	t.Helper()
	data, err := cvpdf.NewRenderer().PDF(resume)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestThePDFIsReproducible(t *testing.T) {
	if !bytes.Equal(render(t, resume(t, "Dániel")), render(t, resume(t, "Dániel"))) {
		t.Error("two renderings of one CV differ")
	}
}

func TestThePDFEmbedsItsFontAndLinks(t *testing.T) {
	data := render(t, resume(t, "Dániel"))
	if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/FontFile2")) {
		t.Error("no embedded font")
	}
	if !bytes.Contains(data, []byte("/URI (https://example.com)")) {
		t.Error("the link in the summary is lost")
	}
}

func TestADescriptionTallerThanAPageRunsOn(t *testing.T) {
	long := resume(t, "Dániel")
	long.Experience[0].Summary = cv.Text{{Text: strings.Repeat("Measured a pulse with a camera and wrote it down. ", 300)}}
	if data := render(t, long); !bytes.Contains(data, []byte("/Count 4")) {
		t.Error("the description does not run on")
	}
}
