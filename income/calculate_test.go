package income_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
)

func days(from, to string) kit.Period {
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

func earned(t *testing.T, p kit.Portfolio, c kit.Catalog, args kit.Params) income.Result {
	t.Helper()
	got, err := income.Calculate(p, c, args)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestEarnedAndPaidAreIndependent(t *testing.T) {
	from := kit.MustDate("2027-01-01")
	maturity := from.AddDays(100)
	p := kit.Period{From: maturity.AddDays(-10), To: maturity}
	issue := kit.Bond{
		ID: "A", Currency: "RUB", Maturity: maturity, PaymentCoverage: &p,
		Coupons:    []kit.Coupon{{AccrualStart: from, AccrualEnd: maturity, PaymentDate: maturity, Amount: kit.Amount(100000)}},
		Repayments: []kit.Repayment{{PaymentDate: maturity, Type: kit.PaymentRedemption, Amount: kit.Amount(100000)}},
	}
	h, c := inputs(t, map[string]int64{"A": 1}, issue)
	r := earned(t, h, c, kit.Params{Period: p})
	paid, err := cashflow.Calculate(h, c, kit.Params{Period: p})
	if err != nil || r.Total != 10000 || paid.Totals.Coupons != 100000 || paid.Totals.Redemptions != 100000 ||
		!r.Complete || len(r.Accruals) != 1 || r.Accruals[0].Period.To != maturity.AddDays(-1) {
		t.Fatalf("accrued %+v, paid %+v, error %v", r, paid, err)
	}
	issue.PaymentCoverage = nil
	issue.Repayments[0].Amount = nil
	issue.Coupons[0].PaymentDate = maturity.AddDays(7)
	_, c = inputs(t, h.Holdings(), issue)
	if shifted := earned(t, h, c, kit.Params{Period: p}); !reflect.DeepEqual(r, shifted) {
		t.Fatalf("payment inputs changed income: %+v", shifted)
	}
}

func TestAccrualCalendarReconciles(t *testing.T) {
	p := days("2028-01-31", "2028-02-02")
	end := p.To.AddDays(1)
	h, c := inputs(t, map[string]int64{"A": 2}, kit.Bond{ID: "A", Currency: "RUB", Maturity: end,
		Coupons: []kit.Coupon{{AccrualStart: p.From, AccrualEnd: end, PaymentDate: end, Amount: kit.Amount(300)}}})
	for _, kind := range []kit.Granularity{kit.Daily, kit.Weekly, kit.Monthly, kit.Quarterly, kit.Yearly, kit.TotalOnly} {
		got := earned(t, h, c, kit.Params{Period: p, Granularity: kind})
		s := got.Series()
		if !got.Complete || !s.Complete || len(got.Warnings) != 0 || got.Total != 600 ||
			s.Granularity != kind || s.Period != p {
			t.Fatalf("unexpected accrual for granularity %d: %+v", kind, got)
		}
		if kind == kit.TotalOnly {
			if got.Accruals != nil || s.Intervals != nil {
				t.Fatalf("unexpected details: %+v", got)
			}
			continue
		}
		var summed kit.Money
		for i, line := range got.Accruals {
			if line.BondID != "A" || line.Quantity != 2 || line.Period != s.Intervals[i].Period ||
				*line.AmountPerBond*2 != *line.Amount || s.Intervals[i].Amount != *line.Amount {
				t.Fatalf("unreconciled line: %+v", line)
			}
			summed += *line.Amount
		}
		if summed != got.Total || (kind == kit.Monthly && (len(s.Intervals) != 2 || s.Intervals[0].Amount != 200)) {
			t.Fatalf("details do not reconcile: %+v", got)
		}
	}
}

func TestEarnedOverflow(t *testing.T) {
	p := days("2028-01-01", "2028-01-01")
	end := p.To.AddDays(1)
	makeBond := func(id string, amount kit.Money) kit.Bond {
		return kit.Bond{ID: id, Currency: "RUB", Maturity: end,
			Coupons: []kit.Coupon{{AccrualStart: p.From, AccrualEnd: end, PaymentDate: end, Amount: kit.Amount(amount)}}}
	}
	for _, holdings := range []map[string]int64{{"A": 2}, {"A": 1, "B": 1}} {
		h, c := inputs(t, holdings, makeBond("A", math.MaxInt64), makeBond("B", 1))
		for _, kind := range []kit.Granularity{kit.Monthly, kit.TotalOnly} {
			got, err := income.Calculate(h, c, kit.Params{Period: p, Granularity: kind})
			if !errors.Is(err, kit.ErrOverflow) || !reflect.DeepEqual(got, income.Result{}) {
				t.Fatalf("overflow returned %+v, %v", got, err)
			}
		}
	}
}

func TestAmortizationDoesNotChangeAccruedIncome(t *testing.T) {
	d := kit.MustDate
	p := days("2028-01-01", "2028-04-01")
	february := d("2028-02-01")
	amortizationDate := d("2028-02-15")
	for _, tc := range []struct {
		name   string
		amount *kit.Money
	}{
		{"known amortization", kit.Amount(25000)},
		{"unknown amortization", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			issue := kit.Bond{
				ID: "A", Currency: "RUB", Maturity: p.To, PaymentCoverage: &p,
				Coupons: []kit.Coupon{
					{AccrualStart: p.From, AccrualEnd: february, PaymentDate: february, Amount: kit.Amount(4000)},
					{AccrualStart: february, AccrualEnd: p.To, PaymentDate: p.To, Amount: kit.Amount(3000)},
				},
				Repayments: []kit.Repayment{
					{PaymentDate: amortizationDate, Type: kit.PaymentAmortization, Amount: tc.amount},
					{PaymentDate: p.To, Type: kit.PaymentRedemption, Amount: kit.Amount(75000)},
				},
			}
			holdings, catalog := inputs(t, map[string]int64{"A": 2}, issue)
			params := kit.Params{Period: p}
			got := earned(t, holdings, catalog, params)
			if got.Total != 14000 || !got.Complete || len(got.Warnings) != 0 {
				t.Fatalf("unexpected accrued income: %+v", got)
			}
			paid, err := cashflow.Calculate(holdings, catalog, params)
			if err != nil {
				t.Fatal(err)
			}
			if !paid.Coupons().Complete || paid.Totals.Coupons != 14000 || !paid.Redemptions().Complete {
				t.Fatalf("amortization affected another payment series: %+v", paid)
			}
			if tc.amount != nil {
				if !paid.Complete || !paid.Amortizations().Complete || !paid.TotalPayments().Complete ||
					len(paid.Warnings) != 0 || paid.Totals.Amortization != 50000 {
					t.Fatalf("known amortization: %+v", paid)
				}
				return
			}
			want := []kit.Warning{{
				Code: kit.UnknownAmount, BondID: "A", PaymentType: kit.PaymentAmortization,
				Period: kit.Period{From: amortizationDate, To: amortizationDate},
			}}
			if paid.Complete || paid.Amortizations().Complete || paid.TotalPayments().Complete ||
				paid.Totals.Amortization != 0 || !reflect.DeepEqual(paid.Warnings, want) ||
				paid.Amortizations().Intervals[1].Complete || paid.TotalPayments().Intervals[1].Complete ||
				!paid.Coupons().Intervals[1].Complete {
				t.Fatalf("unknown amortization: %+v", paid)
			}
		})
	}
}
