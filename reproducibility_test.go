package bondkit_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
)

func TestCalculationReproducibility(t *testing.T) {
	d := kit.MustDate
	p := kit.Period{From: d("2028-12-29"), To: d("2029-01-03")}
	confirmed := kit.Period{From: d("2028-12-30"), To: p.To}
	params := kit.Params{Period: p, Granularity: kit.Weekly}
	issues := []kit.Bond{
		{ID: "B", Currency: "RUB", Maturity: p.To, PaymentCoverage: &p,
			Coupons: []kit.Coupon{{AccrualStart: d("2028-12-31"), AccrualEnd: p.To,
				PaymentDate: p.To.AddDays(1), Amount: kit.Amount(303)}},
			Repayments: []kit.Repayment{{PaymentDate: p.To.AddDays(1), Type: kit.PaymentRedemption, Amount: kit.Amount(10000)}}},
		{ID: "A", Currency: "RUB", Maturity: p.To, PaymentCoverage: &confirmed,
			Coupons: []kit.Coupon{
				{AccrualStart: p.From, AccrualEnd: d("2029-01-02"), PaymentDate: d("2029-01-02"), Amount: kit.Amount(400)},
				{AccrualStart: d("2028-12-27"), AccrualEnd: p.From, PaymentDate: d("2028-12-31")},
			}},
		{ID: "IGNORED", Currency: "RUB", Maturity: p.To},
	}
	type snapshot struct {
		paid   cashflow.Result
		earned income.Result
	}
	run := func(holdings map[string]int64) snapshot {
		t.Helper()
		portfolio, err := kit.NewPortfolio(holdings)
		if err != nil {
			t.Fatal(err)
		}
		catalog, err := kit.NewCatalog(issues)
		if err != nil {
			t.Fatal(err)
		}
		paid, err := cashflow.Calculate(portfolio, catalog, params)
		if err != nil {
			t.Fatal(err)
		}
		earned, err := income.Calculate(portfolio, catalog, params)
		if err != nil {
			t.Fatal(err)
		}
		return snapshot{paid, earned}
	}
	got := run(map[string]int64{"X": 1, "B": 3, "A": 2})
	slices.Reverse(issues[1].Coupons)
	slices.Reverse(issues)
	if again := run(map[string]int64{"A": 2, "B": 3, "X": 1}); !reflect.DeepEqual(got, again) {
		t.Fatalf("reversing input changed the result: %+v", again)
	}
	if got.paid.Totals.Coupons != 800 || got.earned.Total != 1709 || got.paid.Complete || got.earned.Complete {
		t.Fatalf("unexpected totals and completeness: %v, %v", got.paid.Totals, got.earned.Total)
	}
	for i, paid := range got.paid.Coupons().Intervals {
		earned := got.earned.Series().Intervals[i]
		t.Logf("determinism: %s to %s; paid=%d, accrued=%d, clipped=%t, paid complete=%t, accrued complete=%t",
			paid.Period.From, paid.Period.To, paid.Amount, earned.Amount, paid.PartialPeriod, paid.Complete, earned.Complete)
	}
	for _, warnings := range [][]kit.Warning{got.paid.Warnings, got.earned.Warnings} {
		for _, w := range warnings {
			t.Logf("determinism: %s %s %s %s %s", w.Code, w.BondID, w.PaymentType, w.Period.From, w.Period.To)
		}
	}
}

func TestInvalidInputReproducibility(t *testing.T) {
	maturity := kit.MustDate("2028-01-01")
	issues := []kit.Bond{
		{ID: "B", Currency: "RUB"},
		{ID: "A", Currency: "USD", Maturity: maturity},
	}
	_, first := kit.NewCatalog(issues)
	slices.Reverse(issues)
	_, second := kit.NewCatalog(issues)
	var field *kit.ValidationError
	if !errors.Is(first, kit.ErrInvalidInput) || !errors.As(first, &field) || field.BondID != "A" ||
		!reflect.DeepEqual(first, second) {
		t.Fatalf("validation depended on input order: %v, %v", first, second)
	}
	params := kit.Params{Period: kit.Period{From: maturity, To: maturity}, Granularity: 255}
	paid, err := cashflow.Calculate(kit.Portfolio{}, kit.Catalog{}, params)
	if !errors.Is(err, kit.ErrInvalidInput) || !reflect.DeepEqual(paid, cashflow.Result{}) {
		t.Fatalf("invalid cash-flow params returned %+v, %v", paid, err)
	}
	earned, err := income.Calculate(kit.Portfolio{}, kit.Catalog{}, params)
	if !errors.Is(err, kit.ErrInvalidInput) || !reflect.DeepEqual(earned, income.Result{}) {
		t.Fatalf("invalid income params returned %+v, %v", earned, err)
	}
}
