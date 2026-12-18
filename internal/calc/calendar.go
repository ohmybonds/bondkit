// Package calc contains shared calendar and resolution logic for BondKit engines.
package calc

import (
	"sort"
	"time"

	kit "github.com/ohmybonds/bondkit"
)

const secondsPerDay int64 = 24 * 60 * 60

// DayIndex returns the Gregorian day index relative to 1970-01-01 for a valid date.
// The next boundary is index+1 even for December 31, 9999.
func DayIndex(date kit.Date) int {
	t, _ := time.Parse(time.DateOnly, date.String())
	return int(t.Unix() / secondsPerDay)
}

func dateAt(index int) kit.Date {
	y, m, d := time.Unix(int64(index)*secondsPerDay, 0).UTC().Date()
	date, _ := kit.NewDate(y, m, d)
	return date
}

func midnight(year int, month time.Month) int {
	return int(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).Unix() / secondsPerDay)
}

// NewSeries constructs a complete, zero-valued calendar for valid parameters.
func NewSeries(params kit.Params) (kit.Series, error) {
	if !params.Period.Valid() {
		return kit.Series{}, &kit.ValidationError{Field: "Period", Problem: "invalid date bounds"}
	}
	if params.Granularity > kit.TotalOnly {
		return kit.Series{}, &kit.ValidationError{Field: "Granularity", Problem: "unknown calendar detail"}
	}
	series := kit.Series{Period: params.Period, Granularity: params.Granularity, Complete: true}
	if params.Granularity == kit.TotalOnly {
		return series, nil
	}

	end := DayIndex(params.Period.To) + 1
	for cursor := DayIndex(params.Period.From); cursor < end; {
		start, next := bucket(cursor, params.Granularity)
		last := min(next, end)
		series.Intervals = append(series.Intervals, kit.Interval{
			Period:        kit.Period{From: dateAt(cursor), To: dateAt(last - 1)},
			PartialPeriod: cursor != start || last != next,
			Complete:      true,
		})
		cursor = last
	}
	return series, nil
}

func bucket(index int, kind kit.Granularity) (start, end int) {
	t := time.Unix(int64(index)*secondsPerDay, 0).UTC()
	y, m, _ := t.Date()
	switch kind {
	case kit.Daily:
		return index, index + 1
	case kit.Weekly:
		monday := index - (int(t.Weekday())+6)%7
		return monday, monday + 7
	case kit.Quarterly:
		first := time.Month((int(m)-1)/3*3 + 1)
		return midnight(y, first), midnight(y, first+3)
	case kit.Yearly:
		return midnight(y, time.January), midnight(y+1, time.January)
	default:
		return midnight(y, m), midnight(y, m+1)
	}
}

// Overlap returns the intersection of two inclusive periods.
func Overlap(a, b kit.Period) (kit.Period, bool) {
	p := a
	if p.From.Compare(b.From) < 0 {
		p.From = b.From
	}
	if p.To.Compare(b.To) > 0 {
		p.To = b.To
	}
	return p, p.Valid()
}

// VisitIntervals visits only the buckets intersecting span. With TotalOnly it
// visits the request overlap once with index -1, without constructing a calendar.
func VisitIntervals(series kit.Series, span kit.Period, visit func(int, kit.Period) error) error {
	span, ok := Overlap(series.Period, span)
	if !ok {
		return nil
	}
	if series.Granularity == kit.TotalOnly {
		return visit(-1, span)
	}

	first := sort.Search(len(series.Intervals), func(i int) bool {
		return series.Intervals[i].Period.To.Compare(span.From) >= 0
	})
	for i := first; i < len(series.Intervals); i++ {
		overlap, ok := Overlap(series.Intervals[i].Period, span)
		if !ok {
			break
		}
		if err := visit(i, overlap); err != nil {
			return err
		}
	}
	return nil
}
