package income

import (
	"cmp"
	"fmt"
	"slices"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/internal/calc"
)

// Accrual is the contribution of one coupon to an interval. AmountPerBond and
// Amount are whole kopecks, or both nil when the coupon amount is unknown.
type Accrual struct {
	BondID                string
	Period                kit.Period
	Quantity              int64
	AmountPerBond, Amount *kit.Money
}

// Result contains the known gross accrued coupon income for a requested period.
type Result struct {
	Period      kit.Period
	Granularity kit.Granularity
	Total       kit.Money
	Accruals    []Accrual
	Complete    bool
	Warnings    []kit.Warning

	series kit.Series
}

// Series returns the accrued coupon income series.
func (r Result) Series() kit.Series {
	s := r.series
	s.Intervals = slices.Clone(s.Intervals)
	return s
}

// Calculate allocates gross coupon income by civil day over the inclusive
// request period. Supply all overlapping accrual periods, even if a coupon is
// paid later. An invalid input or overflow returns a zero Result and an error.
func Calculate(portfolio kit.Portfolio, catalog kit.Catalog, params kit.Params) (Result, error) {
	series, err := calc.NewSeries(params)
	if err != nil {
		return Result{}, err
	}
	result := Result{Period: params.Period, Granularity: params.Granularity, series: series}
	missing, err := calc.VisitHoldings(portfolio, catalog, params.Period, result.addIssue)
	if err != nil {
		return Result{}, err
	}
	result.Warnings = append(result.Warnings, missing...)
	calc.SortWarnings(result.Warnings)
	calc.ApplyWarnings(&result.series, result.Warnings, "")
	slices.SortFunc(result.Accruals, func(a, b Accrual) int {
		return cmp.Or(a.Period.From.Compare(b.Period.From), cmp.Compare(a.BondID, b.BondID), a.Period.To.Compare(b.Period.To))
	})
	result.Complete = result.series.Complete
	return result, nil
}

func (r *Result) addIssue(issue kit.Bond, qty int64) error {
	if r.Period.From.Compare(issue.Maturity) >= 0 {
		return nil
	}
	active, _ := calc.Overlap(r.Period, kit.Period{From: r.Period.From, To: issue.Maturity.AddDays(-1)})
	// The catalog owns a separate snapshot. Get has copied this schedule for us.
	slices.SortFunc(issue.Coupons, func(a, b kit.Coupon) int {
		return a.AccrualStart.Compare(b.AccrualStart)
	})
	cursor := active.From
	for _, coupon := range issue.Coupons {
		if !coupon.AccrualStart.Valid() {
			continue
		}
		span, ok := calc.Overlap(active, kit.Period{From: coupon.AccrualStart, To: coupon.AccrualEnd.AddDays(-1)})
		if !ok {
			continue
		}
		if cursor.Compare(span.From) < 0 {
			r.warn(kit.AccrualGap, issue.ID, kit.Period{From: cursor, To: span.From.AddDays(-1)})
		}
		if coupon.Amount == nil {
			r.warn(kit.UnknownAmount, issue.ID, span)
		}
		if err := r.addAccrual(issue.ID, coupon, qty, span); err != nil {
			return err
		}
		cursor = span.To.AddDays(1)
	}
	if cursor.Compare(active.To) <= 0 {
		r.warn(kit.AccrualGap, issue.ID, kit.Period{From: cursor, To: active.To})
	}
	return nil
}

func (r *Result) warn(code kit.WarningCode, id string, span kit.Period) {
	r.Warnings = append(r.Warnings, kit.Warning{
		Code: code, BondID: id, Period: span, PaymentType: kit.PaymentCoupon,
	})
}

func (r *Result) addAccrual(id string, coupon kit.Coupon, qty int64, span kit.Period) error {
	err := calc.VisitIntervals(r.series, span, func(index int, period kit.Period) error {
		line := Accrual{BondID: id, Period: period, Quantity: qty}
		if coupon.Amount != nil {
			perBond, amount, err := allocate(coupon, period, qty)
			if err != nil {
				return err
			}
			r.Total, err = r.Total.Add(amount)
			if err != nil {
				return err
			}
			if index >= 0 {
				line.AmountPerBond, line.Amount = kit.Amount(perBond), kit.Amount(amount)
				// Every contribution is nonnegative, so the checked total also bounds the interval.
				r.series.Intervals[index].Amount += amount
			}
		}
		if index >= 0 {
			r.Accruals = append(r.Accruals, line)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("accrual for issue %q starting %s: %w", id, coupon.AccrualStart, err)
	}
	return nil
}
