package blog

import (
	"fmt"
	"time"
)

const isoDate = "2006-01-02"

type Date struct {
	time time.Time
}

func ParseDate(text string) (Date, error) {
	parsed, err := time.Parse(isoDate, text)
	if err != nil {
		return Date{}, fmt.Errorf("%q is not a date like 2024-10-20", text)
	}
	return Date{time: parsed}, nil
}

func DateOf(moment time.Time) Date {
	year, month, day := moment.Date()
	return Date{time: time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func (d Date) String() string         { return d.time.Format(isoDate) }
func (d Date) After(other Date) bool  { return d.time.After(other.time) }
func (d Date) IsZero() bool           { return d.time.IsZero() }
func (d Date) MidnightUTC() time.Time { return d.time }
