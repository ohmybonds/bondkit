// Package stats summarizes one BondKit payment or accrual series.
package stats

import (
	"errors"
	"math/big"

	kit "github.com/ohmybonds/bondkit"
)

// ErrNoIntervals indicates that the selected series has no eligible intervals.
var ErrNoIntervals = errors.New("no eligible intervals")

// ErrIncompleteSeries indicates that an eligible interval has incomplete data.
var ErrIncompleteSeries = errors.New("incomplete series")

// Option configures the interval selection. Its zero value leaves the default unchanged.
type Option struct {
	fullPeriodsOnly bool
}

// FullPeriodsOnly excludes calendar intervals clipped by the request boundaries.
func FullPeriodsOnly() Option { return Option{fullPeriodsOnly: true} }

// Summary describes the selected intervals of one series. Total and Average are
// in whole kopecks. Equal extrema identify the earliest interval.
type Summary struct {
	Count, ZeroCount int
	Total, Average   kit.Money
	Min, Max         kit.Interval
}

// Calculate gives each selected interval equal weight, including confirmed zeros.
// Average rounds to the nearest kopeck with ties toward positive infinity. An
// empty or incomplete selection returns a zero Summary and an error.
func Calculate(series kit.Series, options ...Option) (Summary, error) {
	fullOnly := false
	for _, option := range options {
		fullOnly = fullOnly || option.fullPeriodsOnly
	}
	var result Summary
	var total, amount big.Int
	for _, interval := range series.Intervals {
		if fullOnly && interval.PartialPeriod {
			continue
		}
		if !interval.Complete {
			return Summary{}, ErrIncompleteSeries
		}
		if result.Count == 0 || interval.Amount < result.Min.Amount || earlierTie(interval, result.Min) {
			result.Min = interval
		}
		if result.Count == 0 || interval.Amount > result.Max.Amount || earlierTie(interval, result.Max) {
			result.Max = interval
		}
		total.Add(&total, amount.SetInt64(int64(interval.Amount)))
		result.Count++
		if interval.Amount == 0 {
			result.ZeroCount++
		}
	}
	if result.Count == 0 {
		return Summary{}, ErrNoIntervals
	}
	if !total.IsInt64() {
		return Summary{}, kit.ErrOverflow
	}
	result.Total = kit.Money(total.Int64())
	result.Average, _ = result.Total.Average(int64(result.Count))
	return result, nil
}

func earlierTie(a, b kit.Interval) bool {
	return a.Amount == b.Amount && a.Period.From.Compare(b.Period.From) < 0
}
