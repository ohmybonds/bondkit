package cashflow_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
)

func period(from, to string) kit.Period {
	return kit.Period{From: kit.MustDate(from), To: kit.MustDate(to)}
}

func inputs(t *testing.T, holdings map[string]int64, bonds ...kit.Bond) (kit.Portfolio, kit.Catalog) {
	t.Helper()
	p, err := kit.NewPortfolio(holdings)
	if err != nil {
		t.Fatal(err)
	}
	c, err := kit.NewCatalog(bonds)
	if err != nil {
		t.Fatal(err)
	}
	return p, c
}

func calculate(t *testing.T, p kit.Portfolio, c kit.Catalog, args kit.Params) cashflow.Result {
	t.Helper()
	got, err := cashflow.Calculate(p, c, args)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestPaymentCalendar(t *testing.T) {
	d := kit.MustDate
	p := period("2028-01-15", "2028-03-10")
	gov := kit.Bond{ID: "GOV", Currency: "RUB", Maturity: d("2028-04-01"), PaymentCoverage: &p,
		Coupons: []kit.Coupon{
			{PaymentDate: d("2028-01-14"), Amount: kit.Amount(99)},
			{PaymentDate: p.From, Amount: kit.Amount(1235)},
			{PaymentDate: p.To, Amount: kit.Amount(110)},
			{PaymentDate: d("2028-03-11"), Amount: kit.Amount(99)},
		}}
	corp := kit.Bond{ID: "CORP", Currency: "RUB", Maturity: gov.Maturity, PaymentCoverage: &p,
		Coupons: []kit.Coupon{{PaymentDate: p.From, Amount: kit.Amount(410)}}}
	holdings, catalog := inputs(t, map[string]int64{"GOV": 2, "CORP": 3}, gov, corp)
	got := calculate(t, holdings, catalog, kit.Params{Period: p})
	coupons := got.Coupons()
	if got.Totals != (cashflow.Totals{Coupons: 3920, Total: 3920}) ||
		len(coupons.Intervals) != 3 || coupons.Intervals[0].Amount != 3700 ||
		coupons.Intervals[1] != (kit.Interval{Period: period("2028-02-01", "2028-02-29"), Complete: true}) ||
		coupons.Intervals[2].Amount != 220 || !coupons.Intervals[0].PartialPeriod || !coupons.Intervals[2].PartialPeriod {
		t.Fatalf("unexpected calendar: %+v, %+v", got.Totals, coupons)
	}
	if len(got.Payments) != 3 || got.Payments[0].BondID != "CORP" || *got.Payments[0].Amount != 1230 ||
		*got.Payments[1].Amount != 2470 || got.Payments[2].Date != p.To {
		t.Fatalf("unexpected line items: %+v", got.Payments)
	}
	noHoldings := calculate(t, kit.Portfolio{}, catalog, kit.Params{Period: p})
	if !noHoldings.Complete || len(noHoldings.Coupons().Intervals) != 3 || noHoldings.Totals != (cashflow.Totals{}) {
		t.Fatalf("unexpected empty portfolio: %+v", noHoldings)
	}
}

func TestPrincipalAndDelayedSettlement(t *testing.T) {
	d := kit.MustDate
	p := period("2028-01-10", "2028-02-03")
	holdings, catalog := inputs(t, map[string]int64{"A": 4, "B": 1},
		kit.Bond{ID: "A", Currency: "RUB", Maturity: d("2028-03-01"), PaymentCoverage: &p,
			Coupons:    []kit.Coupon{{PaymentDate: p.From, Amount: kit.Amount(3441)}},
			Repayments: []kit.Repayment{{PaymentDate: p.From, Type: kit.PaymentAmortization, Amount: kit.Amount(25000)}}},
		kit.Bond{ID: "B", Currency: "RUB", Maturity: d("2028-02-01"), PaymentCoverage: &p,
			Coupons:    []kit.Coupon{{PaymentDate: p.To, Amount: kit.Amount(860)}},
			Repayments: []kit.Repayment{{PaymentDate: p.To, Type: kit.PaymentRedemption, Amount: kit.Amount(25000)}}},
	)
	got := calculate(t, holdings, catalog, kit.Params{Period: p})
	if got.Totals != (cashflow.Totals{Coupons: 14624, Amortization: 100000, Redemptions: 25000, Total: 139624}) ||
		got.TotalPayments().Intervals[0].Amount != 113764 || got.TotalPayments().Intervals[1].Amount != 25860 ||
		got.Amortizations().Intervals[0].Amount != 100000 || got.Redemptions().Intervals[1].Amount != 25000 ||
		len(got.Payments) != 4 || got.Payments[3].Date != p.To || got.Payments[3].Type != kit.PaymentRedemption {
		t.Fatalf("unexpected payments: %+v", got)
	}
	total := calculate(t, holdings, catalog, kit.Params{Period: p, Granularity: kit.TotalOnly})
	if total.Totals != got.Totals || total.Payments != nil || total.TotalPayments().Intervals != nil {
		t.Fatalf("unexpected totals-only result: %+v", total)
	}
}

func TestPaymentOverflow(t *testing.T) {
	p := period("2028-01-01", "2028-01-02")
	b := kit.Bond{ID: "A", Currency: "RUB", Maturity: p.To, PaymentCoverage: &p,
		Coupons:    []kit.Coupon{{PaymentDate: p.From, Amount: kit.Amount(math.MaxInt64)}},
		Repayments: []kit.Repayment{{PaymentDate: p.To, Type: kit.PaymentRedemption, Amount: kit.Amount(1)}}}
	for _, qty := range []int64{1, 2} {
		h, c := inputs(t, map[string]int64{"A": qty}, b)
		got, err := cashflow.Calculate(h, c, kit.Params{Period: p})
		if !errors.Is(err, kit.ErrOverflow) || !reflect.DeepEqual(got, cashflow.Result{}) {
			t.Fatalf("overflow returned %+v, %v", got, err)
		}
	}
}

func TestPaymentsOnDecember31Only(t *testing.T) {
	p := period("2027-12-31", "2027-12-31")
	holdings, catalog := inputs(t, map[string]int64{"A": 1}, kit.Bond{
		ID: "A", Currency: "RUB", Maturity: kit.MustDate("2028-01-02"), PaymentCoverage: &p,
		Coupons: []kit.Coupon{
			{PaymentDate: kit.MustDate("2027-12-30"), Amount: kit.Amount(100)},
			{PaymentDate: p.From, Amount: kit.Amount(250)},
			{PaymentDate: kit.MustDate("2028-01-01"), Amount: kit.Amount(500)},
		},
	})
	got := calculate(t, holdings, catalog, kit.Params{Period: p})
	want := []kit.Interval{{Period: p, Amount: 250, PartialPeriod: true, Complete: true}}
	if got.Totals != (cashflow.Totals{Coupons: 250, Total: 250}) ||
		len(got.Payments) != 1 || got.Payments[0].Date != p.From ||
		!reflect.DeepEqual(got.Coupons().Intervals, want) || !got.Complete {
		t.Fatalf("unexpected one-day result: %+v", got)
	}
}
