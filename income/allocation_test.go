package income

import (
	"errors"
	"math"
	"testing"

	kit "github.com/ohmybonds/bondkit"
)

func TestCouponAllocation(t *testing.T) {
	makeCoupon := func(start, end string, amount kit.Money) kit.Coupon {
		return kit.Coupon{AccrualStart: kit.MustDate(start), AccrualEnd: kit.MustDate(end), Amount: kit.Amount(amount)}
	}
	for _, tc := range []struct {
		name     string
		coupon   kit.Coupon
		from     string
		quantity int64
		want     []kit.Money
	}{
		{"rounding remainder", makeCoupon("2027-01-01", "2027-01-04", 100), "2027-01-01", 2, []kit.Money{33, 34, 33}},
		{"round per bond before multiplying", makeCoupon("2027-01-01", "2027-01-03", 1), "2027-01-01", 3, []kit.Money{1, 0}},
		{"leap day and exclusive end", makeCoupon("2028-02-28", "2028-03-02", 300), "2028-02-28", 1, []kit.Money{100, 100, 100, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := kit.MustDate(tc.from)
			var sum kit.Money
			for i, want := range tc.want {
				day := start.AddDays(i)
				perBond, total, err := allocate(tc.coupon, kit.Period{From: day, To: day}, tc.quantity)
				if err != nil || perBond != want || total != want*kit.Money(tc.quantity) {
					t.Fatalf("%s: got %d per bond, %d total and %v, want %d per bond", day, perBond, total, err, want)
				}
				sum += total
			}
			_, whole, err := allocate(tc.coupon, kit.Period{From: start, To: start.AddDays(len(tc.want) - 1)}, tc.quantity)
			if err != nil || sum != whole {
				t.Fatalf("daily sum %d, whole %d, %v", sum, whole, err)
			}
		})
	}
}

func TestWideCouponAllocation(t *testing.T) {
	start, end := kit.MustDate("9999-12-28"), kit.MustDate("9999-12-31")
	coupon := kit.Coupon{AccrualStart: start, AccrualEnd: end, Amount: kit.Amount(math.MaxInt64)}
	span := kit.Period{From: start, To: end}
	perBond, total, err := allocate(coupon, span, 1)
	if err != nil || perBond != math.MaxInt64 || total != math.MaxInt64 {
		t.Fatalf("wide result: %d / %d, %v", perBond, total, err)
	}
	if _, got, err := allocate(coupon, span, 2); got != 0 || !errors.Is(err, kit.ErrOverflow) {
		t.Fatalf("overflow: %d, %v", got, err)
	}
}
