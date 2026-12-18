package stats_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/stats"
)

func interval(from, to string, amount kit.Money, clipped bool) kit.Interval {
	return kit.Interval{Period: kit.Period{From: kit.MustDate(from), To: kit.MustDate(to)}, Amount: amount, PartialPeriod: clipped, Complete: true}
}

func TestClippingPolicy(t *testing.T) {
	jan := interval("2028-01-15", "2028-01-31", 10, true)
	feb := interval("2028-02-01", "2028-02-29", 100, false)
	mar := interval("2028-03-01", "2028-03-10", 40, true)
	s := kit.Series{Intervals: []kit.Interval{jan, feb, mar}, Complete: true}
	for _, tc := range []struct {
		options []stats.Option
		want    stats.Summary
	}{
		{nil, stats.Summary{Count: 3, Total: 150, Average: 50, Min: jan, Max: feb}},
		{[]stats.Option{stats.FullPeriodsOnly()}, stats.Summary{Count: 1, Total: 100, Average: 100, Min: feb, Max: feb}},
	} {
		got, err := stats.Calculate(s, tc.options...)
		if err != nil || got != tc.want {
			t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
		}
	}
}

func TestZeroCountTiesAndRounding(t *testing.T) {
	jan := interval("2027-01-01", "2027-01-31", 0, false)
	feb := interval("2027-02-01", "2027-02-28", 0, false)
	mar := interval("2027-03-01", "2027-03-31", 0, false)
	s := kit.Series{Intervals: []kit.Interval{mar, jan, feb}, Complete: true}
	got, err := stats.Calculate(s)
	if err != nil || got != (stats.Summary{Count: 3, ZeroCount: 3, Min: jan, Max: jan}) {
		t.Fatalf("unexpected all-zero summary: %+v, %v", got, err)
	}
	feb.Amount = 1
	s.Intervals = []kit.Interval{jan, feb}
	got, err = stats.Calculate(s)
	if err != nil || got != (stats.Summary{Count: 2, ZeroCount: 1, Total: 1, Average: 1, Min: jan, Max: feb}) {
		t.Fatalf("unexpected half-kopeck summary: %+v, %v", got, err)
	}
}

func TestOverflow(t *testing.T) {
	s := kit.Series{Intervals: []kit.Interval{
		interval("2027-01-01", "2027-01-31", math.MaxInt64, false),
		interval("2027-02-01", "2027-02-28", 1, false),
	}}
	if got, err := stats.Calculate(s); got != (stats.Summary{}) || !errors.Is(err, kit.ErrOverflow) {
		t.Fatalf("unexpected overflow result: %+v, %v", got, err)
	}
}

func TestFilterBeforeCompleteness(t *testing.T) {
	jan := interval("2028-01-15", "2028-01-31", 51, true)
	jan.Complete = false
	feb := interval("2028-02-01", "2028-02-29", 75, false)
	s := kit.Series{Intervals: []kit.Interval{jan, feb}, Complete: false}
	original := slices.Clone(s.Intervals)
	if got, err := stats.Calculate(s); got != (stats.Summary{}) || !errors.Is(err, stats.ErrIncompleteSeries) {
		t.Fatalf("unexpected incomplete result: %+v, %v", got, err)
	}
	if got, err := stats.Calculate(s, stats.FullPeriodsOnly()); err != nil ||
		got != (stats.Summary{Count: 1, Total: 75, Average: 75, Min: feb, Max: feb}) {
		t.Fatalf("unexpected selection: %+v, %v", got, err)
	}
	if !reflect.DeepEqual(s.Intervals, original) || s.Complete {
		t.Fatal("statistics changed the input series")
	}
}

func TestNoObservations(t *testing.T) {
	jan := interval("2028-01-15", "2028-01-31", 0, true)
	jan.Complete = false
	empty := kit.Series{Intervals: []kit.Interval{jan}}
	flow, err := cashflow.Calculate(kit.Portfolio{}, kit.Catalog{}, kit.Params{Period: jan.Period, Granularity: kit.TotalOnly})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []kit.Series{empty, flow.Coupons(), {}} {
		got, err := stats.Calculate(s, stats.FullPeriodsOnly())
		if got != (stats.Summary{}) || !errors.Is(err, stats.ErrNoIntervals) || errors.Is(err, stats.ErrIncompleteSeries) {
			t.Fatalf("empty selection returned %+v, %v", got, err)
		}
	}
}
