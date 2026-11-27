package pdf

import (
	"strconv"
	"time"
)

type unit int

const (
	unitDay unit = iota
	unitWeek
	unitMonth
	unitQuarter
	unitYear
	unitDecade
)

type timescale struct {
	from  time.Time
	to    time.Time
	lower unit
	upper unit
	shade bool
}

func pickScale(first, last time.Time, width float64) timescale {
	edge := max(last.Sub(first)/50, 12*time.Hour)
	first, last = first.Add(-edge), last.Add(edge)

	days := last.Sub(first).Hours() / 24
	if days < 1 {
		days = 1
	}
	perDay := width / days

	var s timescale
	switch {
	case perDay >= 3.2:
		s.lower, s.upper, s.shade = unitDay, unitMonth, true
	case perDay >= 0.6:
		s.lower, s.upper = unitWeek, unitMonth
	case perDay >= 0.16:
		s.lower, s.upper = unitMonth, unitYear
	case perDay >= 0.035:
		s.lower, s.upper = unitQuarter, unitYear
	default:
		s.lower, s.upper = unitYear, unitDecade
	}

	s.from = floor(first, s.lower)
	s.to = step(floor(last, s.lower), s.lower)

	return s
}

func floor(t time.Time, u unit) time.Time {
	y, m, d := t.Date()

	switch u {
	case unitDay:
		return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	case unitWeek:
		day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
	case unitMonth:
		return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	case unitQuarter:
		return time.Date(y, time.Month((int(m)-1)/3*3+1), 1, 0, 0, 0, 0, time.UTC)
	case unitYear:
		return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC)
	default:
		return time.Date(y-y%10, 1, 1, 0, 0, 0, 0, time.UTC)
	}
}

func step(t time.Time, u unit) time.Time {
	switch u {
	case unitDay:
		return t.AddDate(0, 0, 1)
	case unitWeek:
		return t.AddDate(0, 0, 7)
	case unitMonth:
		return t.AddDate(0, 1, 0)
	case unitQuarter:
		return t.AddDate(0, 3, 0)
	case unitYear:
		return t.AddDate(1, 0, 0)
	default:
		return t.AddDate(10, 0, 0)
	}
}

func labels(t time.Time, u unit, upper bool) []string {
	switch u {
	case unitDay:
		return []string{strconv.Itoa(t.Day())}
	case unitWeek:
		return []string{strconv.Itoa(t.Day())}
	case unitMonth:
		if upper {
			return []string{t.Format("January 2006"), t.Format("Jan 2006"), t.Format("Jan")}
		}
		return []string{t.Format("January"), t.Format("Jan"), t.Format("Jan")[:1]}
	case unitQuarter:
		return []string{"Q" + strconv.Itoa((int(t.Month())-1)/3+1)}
	case unitYear:
		return []string{strconv.Itoa(t.Year()), "'" + t.Format("06")}
	default:
		return []string{strconv.Itoa(t.Year()) + "s"}
	}
}
