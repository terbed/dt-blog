package cvtext_test

import (
	"testing"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/cvtext"
)

func month(t *testing.T, text string) cv.Month {
	t.Helper()
	parsed, err := cv.ParseMonth(text)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func between(t *testing.T, start, end string) cv.Period {
	t.Helper()
	period, err := cv.Between(month(t, start), month(t, end))
	if err != nil {
		t.Fatal(err)
	}
	return period
}

func TestThePlainTextCVReadsLikeALog(t *testing.T) {
	writer := cvtext.NewWriter(&cvtext.WriterConfig{Columns: 40})
	got := writer.Write(cv.CV{
		Name: "Dániel Terbe", Headline: "Researcher", Email: "d@e.f",
		Experience: []cv.Position{{
			Role: "Developer", Organization: "Institute", Abbreviation: "SZTAKI", Location: "Budapest",
			Period: cv.Ongoing(month(t, "2017-08")), Summary: cv.Text{{Text: "Measures the pulse with ordinary cameras."}},
		}},
		Education: []cv.Degree{
			{Title: "MSc", Institution: "Pázmány", Location: "Budapest", Period: between(t, "2016", "2019"), Details: []cv.Detail{{Text: cv.Text{{Text: "Bionics."}}}}},
			{Title: "BSc", Institution: "Eötvös", Period: between(t, "2013", "2017"), Details: []cv.Detail{{Label: "Thesis", Text: cv.Text{{Text: "Neurons."}}}}},
		},
		Skills:       []cv.SkillGroup{{Name: "Systems", Items: []string{"Rust", "Go"}}, {Name: "Data", Items: []string{"Python"}}},
		Publications: []cv.Publication{{Title: "Noise", Authors: []string{"D. Terbe"}, Date: month(t, "2024-01"), Journal: "Sensors", Volume: "24", Pages: "948", DOI: "10.3/s"}},
	})
	want := `Dániel Terbe
Researcher

d@e.f


EXPERIENCE

●  Developer
   Institute (SZTAKI), Budapest
   2017-08 – now

   Measures the pulse with ordinary
   cameras.


EDUCATION

●  MSc
│  Pázmány, Budapest
│  2016 – 2019
│
│  Bionics.
│
●  BSc
   Eötvös
   2013 – 2017

   Thesis: Neurons.


SKILLS

    Systems:  Rust, Go
    Data:     Python


PUBLICATIONS

2024-01  Noise
         D. Terbe
         Sensors 24, 948
         doi:10.3/s


CONFERENCES
`
	if got != want {
		t.Errorf("got\n%s", got)
	}
}
