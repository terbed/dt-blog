package timeline

import (
	"cmp"
	"math"
	"slices"

	"terbe.dev/site/internal/cv"
)

type Entry struct {
	Title        string
	Organization string
	URL          string
	Unit         string
	Location     string
	Period       cv.Period
	Details      []cv.Detail
}

func (e Entry) Place() string {
	if e.Unit == "" {
		return e.Organization
	}
	return e.Organization + ", " + e.Unit
}

func Education(degrees []cv.Degree) []Entry {
	entries := make([]Entry, len(degrees))
	for index, degree := range degrees {
		entries[index] = Entry{
			Title: degree.Title, Organization: degree.Institution, Location: degree.Location,
			Period: degree.Period, Details: degree.Details,
		}
	}
	return newestFirst(entries)
}

func Experience(positions []cv.Position) []Entry {
	entries := make([]Entry, len(positions))
	for index, position := range positions {
		organization := position.Organization
		if position.Abbreviation != "" {
			organization += " (" + position.Abbreviation + ")"
		}
		entries[index] = Entry{
			Title: position.Role, Organization: organization, URL: position.URL,
			Unit: position.Unit, Location: position.Location, Period: position.Period,
			Details: []cv.Detail{{Text: position.Summary}},
		}
	}
	return newestFirst(entries)
}

func newestFirst(entries []Entry) []Entry {
	slices.SortStableFunc(entries, func(a, b Entry) int {
		return cmp.Or(
			cmp.Compare(finished(b.Period), finished(a.Period)),
			cmp.Compare(b.Period.Start().Ordinal(), a.Period.Start().Ordinal()),
		)
	})
	return entries
}

func finished(period cv.Period) int {
	end, ended := period.End()
	if !ended {
		return math.MaxInt
	}
	return end.Ordinal()
}
