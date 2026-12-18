package income_test

import (
	"reflect"
	"testing"

	kit "github.com/ohmybonds/bondkit"
)

func TestAccrualCoverage(t *testing.T) {
	d := kit.MustDate
	p := days("2028-01-01", "2028-06-30")
	certified := days("2028-01-01", "2028-06-30")
	coupon := func(start, end, paid string, amount *kit.Money) kit.Coupon {
		return kit.Coupon{AccrualStart: d(start), AccrualEnd: d(end), PaymentDate: d(paid), Amount: amount}
	}
	b := kit.Bond{ID: "A", Currency: "RUB", Maturity: d("2028-06-01"), PaymentCoverage: nil,
		Coupons: []kit.Coupon{
			coupon("2028-04-01", "2028-05-01", "2028-07-01", kit.Amount(300)),
			coupon("2028-02-01", "2028-03-01", "2028-06-01", nil),
			coupon("2028-01-02", "2028-02-01", "2028-03-01", kit.Amount(0)),
			{PaymentDate: d("2028-06-02"), Amount: kit.Amount(1000)},
		}}
	warning := func(code kit.WarningCode, from, to string) kit.Warning {
		return kit.Warning{Code: code, BondID: "A", Period: days(from, to), PaymentType: kit.PaymentCoupon}
	}
	want := []kit.Warning{
		warning(kit.AccrualGap, "2028-01-01", "2028-01-01"),
		warning(kit.UnknownAmount, "2028-02-01", "2028-02-29"),
		warning(kit.AccrualGap, "2028-03-01", "2028-03-31"),
		warning(kit.AccrualGap, "2028-05-01", "2028-05-31"),
	}
	h, c := inputs(t, map[string]int64{"A": 1}, b)
	monthly := earned(t, h, c, kit.Params{Period: p})
	if monthly.Complete || monthly.Total != 300 || !reflect.DeepEqual(monthly.Warnings, want) || len(monthly.Accruals) != 3 ||
		monthly.Accruals[0].Amount == nil || *monthly.Accruals[0].Amount != 0 ||
		monthly.Accruals[1].Amount != nil || monthly.Accruals[1].AmountPerBond != nil {
		t.Fatalf("unexpected coverage: %+v", monthly)
	}
	for i, m := range monthly.Series().Intervals {
		if m.Complete != (i == 3 || i == 5) {
			t.Errorf("unexpected completeness: %+v", m)
		}
	}
	b.PaymentCoverage = &certified
	_, c = inputs(t, h.Holdings(), b)
	total := earned(t, h, c, kit.Params{Period: p, Granularity: kit.TotalOnly})
	if !reflect.DeepEqual(total.Warnings, want) || total.Complete || total.Total != 300 || total.Series().Complete {
		t.Fatalf("unexpected totals-only coverage: %+v", total)
	}
}

func TestMissingIssueAndMaturityLimit(t *testing.T) {
	p := days("0001-01-01", "0001-01-03")
	h, c := inputs(t, map[string]int64{"A": 1, "B": 2}, kit.Bond{ID: "A", Currency: "RUB", Maturity: p.From},
		kit.Bond{ID: "C", Currency: "RUB", Maturity: p.To})
	r := earned(t, h, c, kit.Params{Period: p, Granularity: kit.Daily})
	want := []kit.Warning{{Code: kit.MissingIssue, BondID: "B", Period: p}}
	if !reflect.DeepEqual(r.Warnings, want) || r.Total != 0 || r.Accruals != nil || r.Complete {
		t.Fatalf("unexpected missing issue or maturity coverage: %+v", r)
	}
	for _, interval := range r.Series().Intervals {
		if interval.Complete {
			t.Errorf("missing issue must affect the entire range: %+v", interval)
		}
	}
}
