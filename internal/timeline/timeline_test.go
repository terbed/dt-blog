package timeline_test

import (
	"testing"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/timeline"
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

func assertOrder(t *testing.T, got []timeline.Entry, first, second string) {
	t.Helper()
	if len(got) != 2 || got[0].Title != first || got[1].Title != second {
		t.Errorf("got %+v, want %s before %s", got, first, second)
	}
}

func TestEntriesAreOrderedByWhenTheyFinished(t *testing.T) {
	t.Run("the latest end first, whichever started later", func(t *testing.T) {
		assertOrder(t, timeline.Experience([]cv.Position{
			{Role: "Intern", Period: between(t, "2016-03", "2016-06")},
			{Role: "Researcher", Period: between(t, "2015-09", "2020-01")},
		}), "Researcher", "Intern")
	})
	t.Run("an ongoing entry before a finished one", func(t *testing.T) {
		assertOrder(t, timeline.Experience([]cv.Position{
			{Role: "Consultant", Period: between(t, "2020-10", "2021-01")},
			{Role: "Developer", Period: cv.Ongoing(month(t, "2017-08"))},
		}), "Developer", "Consultant")
	})
	t.Run("the latest start first among ongoing entries", func(t *testing.T) {
		assertOrder(t, timeline.Experience([]cv.Position{
			{Role: "Older", Period: cv.Ongoing(month(t, "2017-08"))},
			{Role: "Newer", Period: cv.Ongoing(month(t, "2022-01"))},
		}), "Newer", "Older")
	})
	t.Run("the latest start first among entries that ended together", func(t *testing.T) {
		assertOrder(t, timeline.Experience([]cv.Position{
			{Role: "Longer", Period: between(t, "2015-01", "2020-01")},
			{Role: "Shorter", Period: between(t, "2018-01", "2020-01")},
		}), "Shorter", "Longer")
	})
	t.Run("degrees by the same rule", func(t *testing.T) {
		assertOrder(t, timeline.Education([]cv.Degree{
			{Title: "BSc", Period: between(t, "2013", "2017")},
			{Title: "MSc", Period: between(t, "2017", "2021")},
		}), "MSc", "BSc")
	})
}

func TestAnOrganizationIsFollowedByItsAbbreviationAndUnit(t *testing.T) {
	period := cv.Ongoing(month(t, "2017-08"))
	full := timeline.Experience([]cv.Position{{Organization: "Institute", Abbreviation: "SZTAKI", Unit: "Laboratory", Period: period}})[0]
	if full.Place() != "Institute (SZTAKI), Laboratory" {
		t.Errorf("got %s", full.Place())
	}
	plain := timeline.Experience([]cv.Position{{Organization: "Turbine", Period: period}})[0]
	if plain.Place() != "Turbine" {
		t.Errorf("got %s", plain.Place())
	}
}
