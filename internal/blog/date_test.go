package blog_test

import (
	"testing"
	"time"

	"terbe.dev/site/internal/blog"
)

func TestParseDateReadsISODates(t *testing.T) {
	date, err := blog.ParseDate("2024-10-20")
	if err != nil {
		t.Fatal(err)
	}
	if date.String() != "2024-10-20" {
		t.Errorf("got %s", date)
	}
}

func TestParseDateRejectsDaysThatDoNotExist(t *testing.T) {
	if _, err := blog.ParseDate("2024-02-30"); err == nil {
		t.Error("30 February was accepted")
	}
}

func TestDateOfKeepsTheLocalCalendarDay(t *testing.T) {
	budapest := time.FixedZone("CET", 3600)
	date := blog.DateOf(time.Date(2026, 1, 1, 0, 30, 0, 0, budapest))
	if date.String() != "2026-01-01" {
		t.Errorf("got %s", date)
	}
}
