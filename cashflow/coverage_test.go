package cashflow_test

import (
	"reflect"
	"slices"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
)

func TestMissingPrincipalDoesNotAffectCoupons(t *testing.T) {
	p := period("2027-01-01", "2027-03-31")
	maturity := kit.MustDate("2027-02-01")
	issue := kit.Bond{ID: "A", Currency: "RUB", PaymentCoverage: &p, Maturity: maturity,
		Coupons: []kit.Coupon{{PaymentDate: maturity, Amount: kit.Amount(10000)}}}
	h, c := inputs(t, map[string]int64{"A": 1}, issue)
	r := calculate(t, h, c, kit.Params{Period: p})
	want := []kit.Warning{{Code: kit.MissingRedemption, BondID: "A", PaymentType: kit.PaymentRedemption, Period: period("2027-02-01", "2027-02-01")}}
	if !reflect.DeepEqual(r.Warnings, want) || r.Complete || !r.Coupons().Complete || !r.Amortizations().Complete ||
		r.Redemptions().Complete || r.TotalPayments().Complete || r.Totals.Coupons != 10000 {
		t.Fatalf("unexpected completeness: %+v", r)
	}
	for i, interval := range r.Redemptions().Intervals {
		if interval.Complete == (i == 1) {
			t.Errorf("unexpected redemption completeness: %+v", interval)
		}
	}
	issue.Repayments = []kit.Repayment{{PaymentDate: kit.MustDate("2027-04-03"), Type: kit.PaymentRedemption, Amount: kit.Amount(10)}}
	h, c = inputs(t, h.Holdings(), issue)
	r = calculate(t, h, c, kit.Params{Period: p})
	if !r.Complete || len(r.Warnings) != 0 || r.Totals.Redemptions != 0 {
		t.Fatalf("unexpected warning or payment for delayed redemption: %+v", r)
	}
}

func TestPaymentCoverageKeepsKnownTotals(t *testing.T) {
	p := period("2027-01-01", "2027-04-30")
	certified := period("2027-02-01", "2027-02-28")
	maturity := kit.MustDate("2027-03-01")
	settlement := kit.MustDate("2027-03-03")
	b := kit.Bond{ID: "A", Currency: "RUB", Maturity: maturity, PaymentCoverage: &certified,
		Coupons:    []kit.Coupon{{PaymentDate: p.From, Amount: kit.Amount(10000)}},
		Repayments: []kit.Repayment{{PaymentDate: settlement, Type: kit.PaymentRedemption, Amount: kit.Amount(10)}}}
	for _, tc := range []struct {
		coverage *kit.Period
		want     []kit.Warning
	}{
		{nil, []kit.Warning{{Code: kit.ScheduleGap, BondID: "A", Period: period("2027-01-01", "2027-03-03")}}},
		{&certified, []kit.Warning{
			{Code: kit.ScheduleGap, BondID: "A", Period: period("2027-01-01", "2027-01-31")},
			{Code: kit.ScheduleGap, BondID: "A", Period: period("2027-03-01", "2027-03-03")},
		}},
	} {
		b.PaymentCoverage = tc.coverage
		h, c := inputs(t, map[string]int64{"A": 1}, b)
		got := calculate(t, h, c, kit.Params{Period: p})
		total := calculate(t, h, c, kit.Params{Period: p, Granularity: kit.TotalOnly})
		if got.Complete || got.Coupons().Complete || got.Amortizations().Complete || got.Redemptions().Complete ||
			!got.Coupons().Intervals[3].Complete || got.Totals != (cashflow.Totals{Coupons: 10000, Redemptions: 10, Total: 10010}) ||
			!reflect.DeepEqual(got.Warnings, tc.want) || !reflect.DeepEqual(total.Warnings, got.Warnings) ||
			total.Complete != got.Complete || total.Totals != got.Totals || len(total.Payments) != 0 {
			t.Fatalf("unexpected scope or totals: %+v, totals-only %+v", got, total)
		}
	}
}

func TestUnknownAndZeroPayments(t *testing.T) {
	p := period("2027-03-01", "2027-03-02")
	b := kit.Bond{ID: "A", Currency: "RUB", Maturity: p.To, PaymentCoverage: &p,
		Coupons:    []kit.Coupon{{PaymentDate: p.To}, {PaymentDate: p.From, Amount: kit.Amount(0)}},
		Repayments: []kit.Repayment{{PaymentDate: p.To, Type: kit.PaymentRedemption}}}
	h, c := inputs(t, map[string]int64{"A": 1}, b)
	params := kit.Params{Period: p, Granularity: kit.Daily}
	got := calculate(t, h, c, params)
	warnings := []kit.Warning{
		{Code: kit.UnknownAmount, BondID: "A", Period: kit.Period{From: p.To, To: p.To}, PaymentType: kit.PaymentCoupon},
		{Code: kit.UnknownAmount, BondID: "A", Period: kit.Period{From: p.To, To: p.To}, PaymentType: kit.PaymentRedemption},
	}
	if !reflect.DeepEqual(got.Warnings, warnings) || len(got.Payments) != 3 ||
		got.Payments[0].Amount == nil || *got.Payments[0].Amount != 0 || got.Payments[1].Amount != nil ||
		!got.Coupons().Intervals[0].Complete || got.Coupons().Intervals[1].Complete || !got.Amortizations().Complete {
		t.Fatalf("unexpected unknown or zero: %+v", got)
	}
	slices.Reverse(b.Coupons)
	_, c = inputs(t, h.Holdings(), b)
	if again := calculate(t, h, c, params); !reflect.DeepEqual(again, got) {
		t.Fatalf("reversing input changed the result: %+v", again)
	}
}

func TestUnknownCouponPreservesKnownRedemption(t *testing.T) {
	p := period("2027-03-01", "2027-03-01")
	holdings, catalog := inputs(t, map[string]int64{"A": 1}, kit.Bond{
		ID: "A", Currency: "RUB", Maturity: p.To, PaymentCoverage: &p,
		Coupons:    []kit.Coupon{{PaymentDate: p.To}},
		Repayments: []kit.Repayment{{PaymentDate: p.To, Type: kit.PaymentRedemption, Amount: kit.Amount(25000)}},
	})
	got := calculate(t, holdings, catalog, kit.Params{Period: p})
	want := []kit.Warning{{Code: kit.UnknownAmount, BondID: "A", Period: p, PaymentType: kit.PaymentCoupon}}
	redemptions := got.Redemptions()
	if got.Totals != (cashflow.Totals{Redemptions: 25000, Total: 25000}) ||
		!redemptions.Complete || len(redemptions.Intervals) != 1 ||
		!redemptions.Intervals[0].Complete || redemptions.Intervals[0].Amount != 25000 ||
		got.Coupons().Complete || got.TotalPayments().Complete || got.Complete ||
		!reflect.DeepEqual(got.Warnings, want) {
		t.Fatalf("unexpected totals or warning scope: %+v", got)
	}
}
