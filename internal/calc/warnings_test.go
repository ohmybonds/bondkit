package calc

import (
	"reflect"
	"slices"
	"testing"

	kit "github.com/ohmybonds/bondkit"
)

func days(from, to string) kit.Period {
	return kit.Period{From: kit.MustDate(from), To: kit.MustDate(to)}
}

func TestHoldingsResolution(t *testing.T) {
	p, _ := kit.NewPortfolio(map[string]int64{"X": 1, "B": 2, "A": 3})
	range_ := days("2028-01-15", "2028-03-10")
	issues := []kit.Bond{
		{ID: "C", Currency: "RUB", Maturity: range_.To},
		{ID: "A", Currency: "RUB", Maturity: range_.To},
	}
	for range 2 {
		c, err := kit.NewCatalog(issues)
		if err != nil {
			t.Fatal(err)
		}
		var resolved []string
		warnings, err := VisitHoldings(p, c, range_, func(b kit.Bond, qty int64) error {
			if qty != 3 {
				t.Errorf("unexpected quantity: %d", qty)
			}
			resolved = append(resolved, b.ID)
			return nil
		})
		want := []kit.Warning{{Code: kit.MissingIssue, BondID: "B", Period: range_}, {Code: kit.MissingIssue, BondID: "X", Period: range_}}
		if err != nil || !reflect.DeepEqual(resolved, []string{"A"}) || !reflect.DeepEqual(warnings, want) {
			t.Fatalf("resolution: %v, %v, %v", resolved, warnings, err)
		}
		slices.Reverse(issues)
	}
}

func TestWarningsScopeAndOrder(t *testing.T) {
	p := days("2028-01-15", "2028-03-10")
	warnings := []kit.Warning{
		{Code: kit.UnknownAmount, BondID: "A", PaymentType: kit.PaymentRedemption, Period: days("2028-03-05", "2028-03-05")},
		{Code: kit.ScheduleGap, BondID: "A", Period: days("2028-01-30", "2028-02-02")},
	}
	want := []kit.Warning{warnings[1], warnings[0]}
	for range 2 {
		SortWarnings(warnings)
		if !reflect.DeepEqual(warnings, want) {
			t.Fatalf("unexpected order: %+v", warnings)
		}
		coupons, _ := NewSeries(kit.Params{Period: p})
		total, _ := NewSeries(kit.Params{Period: p})
		ApplyWarnings(&coupons, warnings, kit.PaymentCoupon)
		ApplyWarnings(&total, warnings, "")
		if coupons.Complete || coupons.Intervals[0].Complete || coupons.Intervals[1].Complete ||
			!coupons.Intervals[2].Complete || total.Complete || total.Intervals[2].Complete {
			t.Fatalf("unexpected scopes: %+v, %+v", coupons, total)
		}
		slices.Reverse(warnings)
	}
}
