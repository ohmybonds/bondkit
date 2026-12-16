package cashflow_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func TestScheduleCompleteness(t *testing.T) {
	jan := date(2028, time.January, 1)
	feb := date(2028, time.February, 29)
	mar := date(2028, time.March, 10)
	apr := date(2028, time.April, 30)
	full := period(jan, apr)
	short := period(jan, feb)
	got := calculate(t, cashflow.Request{AsOf: jan, Period: full, Positions: []bond.Position{
		position("B-GAP", 1, mar, &short,
			bond.Event{Date: mar, Type: bond.Coupon}),
		position("A-KNOWN", 1, apr.AddDays(2), &full,
			bond.Event{Date: jan, Type: bond.Coupon, AmountPerBond: amount(0)},
			bond.Event{Date: mar, Type: bond.Coupon, AmountPerBond: amount(50000)},
			bond.Event{Date: apr.AddDays(1), Type: bond.Coupon}),
	}})
	want := []cashflow.Warning{
		{Code: cashflow.ScheduleGap, PaymentType: "", BondID: "B-GAP", Period: period(feb.AddDays(1), mar)},
		{Code: cashflow.MissingRedemption, PaymentType: bond.Redemption, BondID: "B-GAP", Period: period(mar, mar)},
		{Code: cashflow.UnknownAmount, PaymentType: bond.Coupon, BondID: "B-GAP", Period: period(mar, mar)},
	}
	if got.Complete || !reflect.DeepEqual(got.Warnings, want) {
		t.Fatalf("expected warnings %+v, got %+v", want, got.Warnings)
	}
	for i, m := range got.Months {
		if m.Complete != (i != 2) {
			t.Errorf("unexpected month completeness %+v", m)
		}
	}
	january := got.Months[0]
	if len(january.Payments) != 1 || january.Payments[0].Amount == nil || *january.Payments[0].Amount != 0 {
		t.Fatalf("explicit zero was lost: %+v", january)
	}
	march := got.Months[2]
	if march.Expected.Coupons != 50000 || len(march.Payments) != 2 ||
		march.Payments[1].Date != mar || march.Payments[1].Amount != nil {
		t.Fatalf("known amount or unknown line item was lost: %+v", march)
	}
}

func TestHistoryCompleteness(t *testing.T) {
	jan := date(2028, time.January, 1)
	asOf := date(2028, time.February, 15)
	to := date(2028, time.March, 31)
	covered := period(jan.AddDays(5), asOf.AddDays(-3))
	req := cashflow.Request{AsOf: asOf, Period: period(jan, to), History: &cashflow.History{Coverage: &covered}}
	got := calculate(t, req)
	want := []cashflow.Warning{
		{Code: cashflow.HistoryGap, PaymentType: "", Period: period(jan, jan.AddDays(4))},
		{Code: cashflow.HistoryGap, PaymentType: "", Period: period(asOf.AddDays(-2), asOf.AddDays(-1))},
	}
	if got.Complete || !reflect.DeepEqual(got.Warnings, want) ||
		got.Months[0].Complete || got.Months[1].Complete || !got.Months[2].Complete {
		t.Fatalf("unexpected partial receipt coverage: %+v", got)
	}
	req.History = nil
	got = calculate(t, req)
	want = []cashflow.Warning{{Code: cashflow.HistoryGap, PaymentType: "", Period: period(jan, asOf.AddDays(-1))}}
	if got.Complete || !reflect.DeepEqual(got.Warnings, want) || !got.Months[2].Complete {
		t.Fatalf("unexpected missing history warning: %+v", got)
	}
	covered = period(jan, asOf.AddDays(-1))
	req.History = &cashflow.History{Coverage: &covered}
	got = calculate(t, req)
	if !got.Complete || len(got.Warnings) != 0 || got.Months[0].Received.Total != 0 {
		t.Fatalf("confirmed zero in history was lost: %+v", got)
	}
}

func TestWarningsIdentifyPaymentsAtMaturity(t *testing.T) {
	maturity := date(2027, time.March, 1)
	coverage := period(maturity, maturity)
	coupon := bond.Event{Date: maturity, Type: bond.Coupon}
	for _, tc := range []struct {
		name       string
		redemption *bond.Money
		wantTypes  []bond.PaymentType
		wantTotal  bond.Money
	}{
		{"two unknown amounts", nil, []bond.PaymentType{bond.Coupon, bond.Redemption}, 0},
		{"known redemption", amount(25000), []bond.PaymentType{bond.Coupon}, 25000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pos := position("X", 1, maturity, &coverage,
				bond.Event{Date: maturity, Type: bond.Redemption, AmountPerBond: tc.redemption}, coupon)
			req := cashflow.Request{AsOf: maturity, Period: coverage, Positions: []bond.Position{pos}}
			got := calculate(t, req)
			var want []cashflow.Warning
			for _, kind := range tc.wantTypes {
				want = append(want, cashflow.Warning{
					Code: cashflow.UnknownAmount, BondID: "X", Period: coverage, PaymentType: kind,
				})
			}
			if !reflect.DeepEqual(got.Warnings, want) || got.Complete || got.Months[0].Complete {
				t.Fatalf("warnings %+v, complete=%t, want warnings %+v and incomplete data", got.Warnings, got.Complete, want)
			}
			totals := cashflow.Totals{Redemptions: tc.wantTotal, Total: tc.wantTotal}
			if got.Expected != totals || got.Combined != totals || got.Received != (cashflow.Totals{}) ||
				got.Months[0].Expected != totals || got.Months[0].Combined != totals {
				t.Fatalf("unexpected totals: flow %+v, month %+v, want %+v", got.Combined, got.Months[0].Combined, totals)
			}
			slices.Reverse(pos.Bond.Events)
			reordered := calculate(t, req)
			if !reflect.DeepEqual(reordered, got) {
				t.Fatalf("reversing events changed the result: %+v, originally %+v", reordered, got)
			}
		})
	}
}
