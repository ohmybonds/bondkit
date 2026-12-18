// Package income calculates gross accrued coupon income under fixed holdings.
package income

import (
	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/internal/calc"
)

// allocate subtracts rounded per-bond cumulative amounts at adjacent civil-day
// boundaries before applying quantity. Each shared boundary cancels when inputs
// are calculated over adjacent periods.
func allocate(coupon kit.Coupon, period kit.Period, quantity int64) (perBond, total kit.Money, err error) {
	start := calc.DayIndex(coupon.AccrualStart)
	length := calc.DayIndex(coupon.AccrualEnd) - start
	before := calc.DayIndex(period.From) - start
	after := calc.DayIndex(period.To) + 1 - start

	perBond = cumulative(*coupon.Amount, length, after) - cumulative(*coupon.Amount, length, before)
	total, err = perBond.Mul(quantity)
	return perBond, total, err
}

func cumulative(amount kit.Money, length, elapsed int) kit.Money {
	days, done := kit.Money(length), kit.Money(min(max(elapsed, 0), length))
	// The quotient product is bounded by amount. The remainder product is
	// bounded by the square of the maximum civil-day count, which fits int64.
	return (amount/days)*done + ((amount%days)*done+days/2)/days
}
