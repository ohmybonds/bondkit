package cashflow

import (
	"cmp"
	"fmt"
	"slices"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/internal/calc"
)

// Calculate returns scheduled payments by payment date over the inclusive period.
// It uses constant quantities and caller-supplied schedules. An invalid input or
// arithmetic overflow returns a zero Result and an error.
func Calculate(portfolio kit.Portfolio, catalog kit.Catalog, params kit.Params) (Result, error) {
	series, err := calc.NewSeries(params)
	if err != nil {
		return Result{}, err
	}
	result := Result{Period: params.Period, Granularity: params.Granularity}
	result.series[allPayments] = series
	for index := range allPayments {
		result.series[index] = series
		result.series[index].Intervals = slices.Clone(series.Intervals)
	}
	warnings, err := calc.VisitHoldings(portfolio, catalog, params.Period, func(issue kit.Bond, qty int64) error {
		latest := issue.Maturity
		for _, coupon := range issue.Coupons {
			if coupon.PaymentDate.Compare(latest) > 0 {
				latest = coupon.PaymentDate
			}
			if err := result.addPayment(issue.ID, coupon.PaymentDate, kit.PaymentCoupon, coupon.Amount, qty); err != nil {
				return err
			}
		}
		hasRedemption := false
		for _, repayment := range issue.Repayments {
			hasRedemption = hasRedemption || repayment.Type == kit.PaymentRedemption
			if repayment.PaymentDate.Compare(latest) > 0 {
				latest = repayment.PaymentDate
			}
			if err := result.addPayment(issue.ID, repayment.PaymentDate, repayment.Type, repayment.Amount, qty); err != nil {
				return err
			}
		}
		if !hasRedemption && result.Period.Contains(issue.Maturity) {
			result.warn(kit.MissingRedemption, issue.ID, kit.PaymentRedemption, issue.Maturity, issue.Maturity)
		}
		result.checkCoverage(issue.ID, latest, issue.PaymentCoverage)
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	result.Warnings = append(result.Warnings, warnings...)
	calc.SortWarnings(result.Warnings)
	slices.SortFunc(result.Payments, func(a, b Payment) int {
		return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.BondID, b.BondID), cmp.Compare(a.Type, b.Type))
	})
	for index, kind := range []kit.PaymentType{kit.PaymentCoupon, kit.PaymentAmortization, kit.PaymentRedemption, ""} {
		calc.ApplyWarnings(&result.series[index], result.Warnings, kind)
	}
	result.Complete = result.series[allPayments].Complete
	return result, nil
}

func (r *Result) addPayment(id string, date kit.Date, kind kit.PaymentType, perBond *kit.Money, qty int64) error {
	if !r.Period.Contains(date) {
		return nil
	}
	payment := Payment{BondID: id, Date: date, Type: kind, Quantity: qty}
	if perBond == nil {
		r.warn(kit.UnknownAmount, id, kind, date, date)
	} else if err := r.sumPayment(&payment, *perBond); err != nil {
		return fmt.Errorf("payment %s for issue %q on %s: %w", kind, id, date, err)
	}
	if r.Granularity != kit.TotalOnly {
		r.Payments = append(r.Payments, payment)
	}
	return nil
}

func (r *Result) sumPayment(payment *Payment, perBond kit.Money) error {
	n, err := perBond.Mul(payment.Quantity)
	if err != nil {
		return err
	}
	sum, err := r.Totals.Total.Add(n)
	if err != nil {
		return err
	}
	r.Totals.Total = sum
	var index int
	// All payments are nonnegative, so a subtotal cannot exceed the checked total.
	switch payment.Type {
	case kit.PaymentAmortization:
		index = amortizations
		r.Totals.Amortization += n
	case kit.PaymentRedemption:
		index = redemptions
		r.Totals.Redemptions += n
	default:
		index = coupons
		r.Totals.Coupons += n
	}
	if r.Granularity == kit.TotalOnly {
		return nil
	}
	payment.Amount = kit.Amount(n)
	day := kit.Period{From: payment.Date, To: payment.Date}
	return calc.VisitIntervals(r.series[allPayments], day, func(i int, _ kit.Period) error {
		r.series[allPayments].Intervals[i].Amount += n
		r.series[index].Intervals[i].Amount += n
		return nil
	})
}
