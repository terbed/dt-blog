package cv_test

import (
	"testing"

	"terbe.dev/site/internal/cv"
)

func month(t *testing.T, text string) cv.Month {
	t.Helper()
	parsed, err := cv.ParseMonth(text)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestMonths(t *testing.T) {
	t.Run("print as written", func(t *testing.T) {
		if got := month(t, "2017-08").String() + " " + month(t, "2017").String(); got != "2017-08 2017" {
			t.Errorf("got %s", got)
		}
	})
	t.Run("a bare year falls between June and August", func(t *testing.T) {
		year := month(t, "2017").Ordinal()
		if year <= month(t, "2017-06").Ordinal() || year >= month(t, "2017-08").Ordinal() {
			t.Errorf("got %d", year)
		}
	})
	t.Run("a thirteenth month is refused", func(t *testing.T) {
		if _, err := cv.ParseMonth("2017-13"); err == nil {
			t.Error("accepted")
		}
	})
}

func TestPeriods(t *testing.T) {
	t.Run("an ongoing period has no end", func(t *testing.T) {
		period := cv.Ongoing(month(t, "2017-08"))
		if _, ended := period.End(); ended || period.String() != "2017-08 – now" {
			t.Errorf("got %s", period)
		}
	})
	t.Run("time runs forward", func(t *testing.T) {
		if _, err := cv.Between(month(t, "2020-01"), month(t, "2019-12")); err == nil {
			t.Error("accepted a period that ends before it starts")
		}
	})
}
