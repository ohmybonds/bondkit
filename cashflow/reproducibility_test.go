package cashflow_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func TestSnapshotReproducibility(t *testing.T) {
	snapshot := func() cashflow.Request {
		from := date(2028, time.December, 15)
		asOf := date(2028, time.December, 31)
		to := date(2029, time.January, 8)
		p := period(from, to)
		return cashflow.Request{Period: p, AsOf: asOf,
			Positions: []bond.Position{
				position("DEMO-B", 3, to.AddDays(1), &p,
					bond.Event{Date: to, Type: bond.Coupon, AmountPerBond: amount(200)},
					bond.Event{Date: asOf, Type: bond.Amortization, AmountPerBond: amount(100)}),
				position("DEMO-A", 1, to, &p,
					bond.Event{Date: to, Type: bond.Redemption, AmountPerBond: amount(25000)},
					bond.Event{Date: asOf, Type: bond.Coupon, AmountPerBond: amount(1000)}),
			},
			History: &cashflow.History{Coverage: &p, Receipts: []cashflow.Receipt{
				{BondID: "DEMO-B", Date: from.AddDays(1), Type: bond.Coupon, Amount: 700},
				{BondID: "DEMO-A", Date: from, Type: bond.Coupon, Amount: 900},
			}},
		}
	}
	original, req := snapshot(), snapshot()
	got := calculate(t, req)
	if !reflect.DeepEqual(req, original) {
		t.Fatal("calculation changed the input snapshot")
	}
	slices.Reverse(req.Positions)
	slices.Reverse(original.Positions)
	if again := calculate(t, req); !reflect.DeepEqual(got, again) {
		t.Fatal("position order changed the calendar, totals, or line items")
	}
	if !reflect.DeepEqual(req, original) {
		t.Fatal("calculation changed the reordered snapshot")
	}
	if !got.Complete || len(got.Months) != 2 || !got.Months[0].PartialPeriod || !got.Months[1].PartialPeriod ||
		got.Received != (cashflow.Totals{Coupons: 1600, Total: 1600}) ||
		got.Expected != (cashflow.Totals{Coupons: 1600, Amortization: 300, Redemptions: 25000, Total: 26900}) ||
		got.Combined != (cashflow.Totals{Coupons: 3200, Amortization: 300, Redemptions: 25000, Total: 28500}) ||
		got.Months[0].Combined.Total != 2900 || got.Months[1].Combined.Total != 25600 ||
		got.CouponStats.Average != 1600 {
		t.Fatalf("totals differ from expected values: %+v", got)
	}
	for _, m := range got.Months {
		t.Logf("%s — %s: received %+v, expected %+v, combined %+v",
			m.Period.From, m.Period.To, m.Received, m.Expected, m.Combined)
	}
}

func TestPositionOrderDoesNotChangeError(t *testing.T) {
	day := date(2028, time.January, 15)
	p := period(day, day)
	huge := bond.Event{Date: day, Type: bond.Coupon, AmountPerBond: amount(math.MaxInt64)}
	for _, tt := range []struct {
		name      string
		positions []bond.Position
		kind      error
	}{
		{"overflow for two issues", []bond.Position{
			position("B", 2, day, &p, huge), position("A", 2, day, &p, huge),
		}, cashflow.ErrOverflow},
		{"invalid quantities for two issues", []bond.Position{
			position("B", 0, day, &p), position("A", -1, day, &p),
		}, cashflow.ErrInvalidRequest},
		{"duplicate with different errors", []bond.Position{
			position("A", 0, day, &p), position("A", -1, bond.Date{}, &p),
		}, cashflow.ErrInvalidRequest},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := cashflow.Request{AsOf: day, Period: p, Positions: tt.positions}
			_, first := cashflow.Calculate(req)
			slices.Reverse(req.Positions)
			_, second := cashflow.Calculate(req)
			if !errors.Is(first, tt.kind) || !reflect.DeepEqual(first, second) {
				t.Fatalf("position order changed the error: %v and %v", first, second)
			}
		})
	}
}
