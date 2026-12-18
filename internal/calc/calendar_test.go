package calc

import (
	"errors"
	"strings"
	"testing"

	kit "github.com/ohmybonds/bondkit"
)

func TestCalendar(t *testing.T) {
	for _, tc := range []struct {
		kind     kit.Granularity
		from, to string
		want     string
	}{
		{0, "2028-01-15", "2028-03-10", "2028-01-15/2028-01-31* 2028-02-01/2028-02-29 2028-03-01/2028-03-10*"},
		{kit.Daily, "2028-02-28", "2028-03-01", "2028-02-28/2028-02-28 2028-02-29/2028-02-29 2028-03-01/2028-03-01"},
		{kit.Weekly, "2028-12-31", "2029-01-07", "2028-12-31/2028-12-31* 2029-01-01/2029-01-07"},
		{kit.Quarterly, "2028-12-31", "2029-01-01", "2028-12-31/2028-12-31* 2029-01-01/2029-01-01*"},
		{kit.Yearly, "2028-12-31", "2029-01-01", "2028-12-31/2028-12-31* 2029-01-01/2029-01-01*"},
		{kit.Monthly, "9999-12-01", "9999-12-31", "9999-12-01/9999-12-31"},
		{kit.Weekly, "9999-12-31", "9999-12-31", "9999-12-31/9999-12-31*"},
		{kit.Daily, "9999-12-31", "9999-12-31", "9999-12-31/9999-12-31"},
		{kit.TotalOnly, "0001-01-01", "9999-12-31", ""},
	} {
		p := kit.Period{From: kit.MustDate(tc.from), To: kit.MustDate(tc.to)}
		result, err := NewSeries(kit.Params{Period: p, Granularity: tc.kind})
		if err != nil || result.Period != p || result.Granularity != tc.kind || !result.Complete {
			t.Fatalf("unexpected series for %v: %+v, %v", tc, result, err)
		}
		var intervals []string
		for _, interval := range result.Intervals {
			if !interval.Complete || interval.Amount != 0 {
				t.Fatalf("unexpected empty interval: %+v", interval)
			}
			label := interval.Period.From.String() + "/" + interval.Period.To.String()
			if interval.PartialPeriod {
				label += "*"
			}
			intervals = append(intervals, label)
		}
		if got := strings.Join(intervals, " "); got != tc.want {
			t.Errorf("%d: %s, want %s", tc.kind, got, tc.want)
		}
	}
}

func TestInvalidCalendar(t *testing.T) {
	from, to := kit.MustDate("2028-01-01"), kit.MustDate("2028-01-02")
	for _, params := range []kit.Params{
		{}, {Period: kit.Period{From: to, To: from}},
		{Period: kit.Period{From: from, To: to}, Granularity: kit.Granularity(255)},
	} {
		got, err := NewSeries(params)
		if got.Period.Valid() || got.Intervals != nil || !errors.Is(err, kit.ErrInvalidInput) {
			t.Fatalf("accepted %+v: %+v, %v", params, got, err)
		}
	}
}

func TestTotalsOnlyVisitsOneSpan(t *testing.T) {
	short := days("2028-01-01", "2028-01-01")
	long := days("0001-01-01", "9999-12-31")
	for _, period := range []kit.Period{short, long} {
		var visits int
		allocations := testing.AllocsPerRun(10, func() {
			visits = 0
			series, err := NewSeries(kit.Params{Period: period, Granularity: kit.TotalOnly})
			if err != nil || series.Intervals != nil {
				t.Fatalf("unexpected totals-only series: %+v, %v", series, err)
			}
			err = VisitIntervals(series, period, func(index int, overlap kit.Period) error {
				visits++
				if index != -1 || overlap != period {
					t.Fatalf("unexpected totals-only visit: %d, %+v", index, overlap)
				}
				return nil
			})
			if err != nil || visits != 1 {
				t.Fatalf("visits=%d, error=%v", visits, err)
			}
		})
		if allocations != 0 {
			t.Fatalf("totals-only traversal allocated %.0f times", allocations)
		}
	}
}
