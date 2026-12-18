// Package cashflow calculates scheduled RUB payments under fixed holdings.
package cashflow

import (
	"slices"

	kit "github.com/ohmybonds/bondkit"
)

// Payment is a scheduled line item. Amount is the total in kopecks for the
// held quantity, or nil when the per-bond amount is unknown.
type Payment struct {
	BondID   string
	Date     kit.Date
	Type     kit.PaymentType
	Quantity int64
	Amount   *kit.Money
}

// Totals holds known payments in kopecks by type and in total.
type Totals struct {
	Coupons, Amortization, Redemptions, Total kit.Money
}

const (
	coupons = iota
	amortizations
	redemptions
	allPayments
)

// Result contains known totals, details and completeness for a scheduled period.
type Result struct {
	Period      kit.Period
	Granularity kit.Granularity
	Totals      Totals
	Payments    []Payment
	Complete    bool
	Warnings    []kit.Warning

	series [4]kit.Series
}

func (r Result) copySeries(index int) kit.Series {
	series := r.series[index]
	series.Intervals = slices.Clone(series.Intervals)
	return series
}

// Coupons returns the coupon payment series.
func (r Result) Coupons() kit.Series { return r.copySeries(coupons) }

// Amortizations returns the interim principal payment series.
func (r Result) Amortizations() kit.Series { return r.copySeries(amortizations) }

// Redemptions returns the final principal payment series.
func (r Result) Redemptions() kit.Series { return r.copySeries(redemptions) }

// TotalPayments returns the combined payment series.
func (r Result) TotalPayments() kit.Series { return r.copySeries(allPayments) }
