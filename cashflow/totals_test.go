package cashflow_test

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func TestPaymentTotals(t *testing.T) {
	jan := date(2028, time.January, 10)
	feb := date(2028, time.February, 10)
	mar := date(2028, time.March, 10)
	p := period(jan, mar)
	req := cashflow.Request{AsOf: feb, Period: p, Positions: []bond.Position{
		position("AMORT", 4, mar.AddDays(1), &p,
			bond.Event{Date: feb, Type: bond.Coupon, AmountPerBond: amount(3441)},
			bond.Event{Date: feb, Type: bond.Amortization, AmountPerBond: amount(25000)}),
		position("FINAL", 1, mar, &p,
			bond.Event{Date: mar, Type: bond.Coupon, AmountPerBond: amount(860)},
			bond.Event{Date: mar, Type: bond.Redemption, AmountPerBond: amount(25000)}),
	}, History: &cashflow.History{
		Coverage: &p,
		Receipts: []cashflow.Receipt{{BondID: "CLOSED", Date: jan, Type: bond.Coupon, Amount: 100}},
	}}
	got := calculate(t, req)
	want := []cashflow.Totals{
		{Coupons: 100, Total: 100},
		{Coupons: 13764, Amortization: 100000, Total: 113764},
		{Coupons: 860, Redemptions: 25000, Total: 25860},
	}
	var monthSum, paymentSum bond.Money
	for i, m := range got.Months {
		if m.Combined != want[i] {
			t.Errorf("month %d: totals %+v, want %+v", i, m.Combined, want[i])
		}
		var sum bond.Money
		for _, payment := range m.Payments {
			if payment.Amount == nil {
				t.Fatal("known amount was lost")
			}
			sum += *payment.Amount
		}
		if m.Combined.Total != sum || m.Received.Total+m.Expected.Total != sum {
			t.Errorf("monthly totals differ from the sum of line items: %+v", m)
		}
		monthSum += m.Combined.Total
		paymentSum += sum
	}
	if got.Received != want[0] ||
		got.Expected != (cashflow.Totals{Coupons: 14624, Amortization: 100000, Redemptions: 25000, Total: 139624}) ||
		got.Combined != (cashflow.Totals{Coupons: 14724, Amortization: 100000, Redemptions: 25000, Total: 139724}) ||
		got.Combined.Total != monthSum || monthSum != paymentSum {
		t.Errorf("period totals do not reconcile: %+v", got)
	}
	for i, expected := range []struct {
		kind bond.PaymentType
		sum  bond.Money
	}{{bond.Amortization, 100000}, {bond.Coupon, 13764}} {
		payment := got.Months[1].Payments[i]
		if payment.Date != feb || payment.BondID != "AMORT" || payment.Type != expected.kind ||
			payment.Quantity != 4 || *payment.Amount != expected.sum {
			t.Errorf("unexpected line item: %+v", payment)
		}
	}
}

func TestOverflow(t *testing.T) {
	jan := date(2028, time.January, 10)
	feb := date(2028, time.February, 10)
	p := period(jan, feb)
	for _, tt := range []struct {
		name     string
		quantity int64
		events   []bond.Event
		history  *cashflow.History
		date     bond.Date
	}{
		{name: "during multiplication", quantity: 2, events: []bond.Event{{Date: feb, Type: bond.Coupon, AmountPerBond: amount(math.MaxInt64)}}, date: feb},
		{name: "across payment types", quantity: 1, events: []bond.Event{
			{Date: feb, Type: bond.Coupon, AmountPerBond: amount(math.MaxInt64)},
			{Date: feb, Type: bond.Amortization, AmountPerBond: amount(1)},
		}, date: feb},
		{name: "across months and sources", quantity: 1, events: []bond.Event{{Date: feb, Type: bond.Coupon, AmountPerBond: amount(1)}},
			history: &cashflow.History{Receipts: []cashflow.Receipt{{Date: jan, BondID: "PAST", Type: bond.Coupon, Amount: math.MaxInt64}}},
			date:    feb},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cashflow.Calculate(cashflow.Request{
				AsOf: feb, Period: p, History: tt.history,
				Positions: []bond.Position{position("LIMIT", tt.quantity, feb.AddDays(1), &p, tt.events...)},
			})
			var detail *cashflow.Error
			if !errors.Is(err, cashflow.ErrOverflow) || !errors.As(err, &detail) ||
				detail.Field == "" || detail.BondID != "LIMIT" || detail.Date != tt.date ||
				!reflect.DeepEqual(got, cashflow.Flow{}) {
				t.Fatalf("expected overflow and a zero flow, got %+v, %v", got, err)
			}
		})
	}
}

func TestCouponStats(t *testing.T) {
	jan := date(2028, time.January, 10)
	feb := date(2028, time.February, 10)
	mar := date(2028, time.March, 10)
	p := period(jan, mar)
	req := cashflow.Request{AsOf: jan, Period: p, Positions: []bond.Position{
		position("COUPON", 1, mar.AddDays(1), &p, bond.Event{Date: jan, Type: bond.Coupon, AmountPerBond: amount(100)}),
		position("REDEMPTION", 1, feb, &p, bond.Event{Date: feb, Type: bond.Redemption, AmountPerBond: amount(100000)}),
	}}
	check := func(want cashflow.CouponStats, total bond.Money) {
		t.Helper()
		got := calculate(t, req)
		if got.CouponStats != want || got.Combined.Total != total {
			t.Fatalf("expected statistics %+v and total %d, got %+v and %d", want, total, got.CouponStats, got.Combined.Total)
		}
	}
	janPeriod := period(jan, date(2028, time.January, 31))
	febPeriod := period(date(2028, time.February, 1), date(2028, time.February, 29))
	want := cashflow.CouponStats{
		Complete: true, Average: 33,
		Min: cashflow.CouponMonth{Period: febPeriod},
		Max: cashflow.CouponMonth{Period: janPeriod, PartialPeriod: true, Amount: 100},
	}
	check(want, 100100)
	req.Positions[0].Bond.Events = append(req.Positions[0].Bond.Events, bond.Event{Date: mar, Type: bond.Coupon})
	want.Complete = false
	check(want, 100100)
	req.Positions = nil
	first := cashflow.CouponMonth{Period: janPeriod, PartialPeriod: true}
	check(cashflow.CouponStats{Complete: true, Min: first, Max: first}, 0)
}
