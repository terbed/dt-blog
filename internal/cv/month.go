package cv

import (
	"fmt"
	"regexp"
	"strconv"
)

const midyear = 7

var monthPattern = regexp.MustCompile(`^(\d{4})(?:-(0[1-9]|1[0-2]))?$`)

type Month struct {
	year  int
	month int
}

func ParseMonth(text string) (Month, error) {
	match := monthPattern.FindStringSubmatch(text)
	if match == nil {
		return Month{}, fmt.Errorf("%q is not a month like 2017-08 or a year like 2017", text)
	}
	year, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	return Month{year: year, month: month}, nil
}

func (m Month) String() string {
	if m.month == 0 {
		return fmt.Sprintf("%04d", m.year)
	}
	return fmt.Sprintf("%04d-%02d", m.year, m.month)
}

func (m Month) Year() int { return m.year }

// Ordinal places a bare year at midsummer, when academic years change hands.
func (m Month) Ordinal() int {
	month := m.month
	if month == 0 {
		month = midyear
	}
	return m.year*12 + month - 1
}

type Period struct {
	start   Month
	end     Month
	ongoing bool
}

func Ongoing(start Month) Period { return Period{start: start, ongoing: true} }

func Between(start, end Month) (Period, error) {
	if end.Ordinal() < start.Ordinal() {
		return Period{}, fmt.Errorf("ends in %s, before it starts in %s", end, start)
	}
	return Period{start: start, end: end}, nil
}

func (p Period) Start() Month { return p.start }

func (p Period) End() (end Month, ended bool) { return p.end, !p.ongoing }

func (p Period) String() string {
	if p.ongoing {
		return p.start.String() + " – now"
	}
	return p.start.String() + " – " + p.end.String()
}
