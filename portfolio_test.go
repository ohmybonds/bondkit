package bondkit

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestPortfolioSnapshots(t *testing.T) {
	newPortfolio := func(holdings map[string]int64) Portfolio {
		t.Helper()
		p, err := NewPortfolio(holdings)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	input := map[string]int64{"A": 10, "C": 4}
	base := newPortfolio(input)
	input["A"] = 1
	delete(base.Holdings(), "A")
	if base.Len() != 2 || !base.Contains("C") || base.Contains("B") || base.Quantity("B") != 0 {
		t.Fatalf("unexpected holdings: %v", base.Holdings())
	}
	for _, tc := range []struct {
		id   string
		want map[string]int64
	}{
		{"A", map[string]int64{"A": 39, "C": 4}},
		{"B", map[string]int64{"A": 10, "B": 29, "C": 4}},
	} {
		purchase := newPortfolio(map[string]int64{tc.id: 29})
		got, err := base.WithAdded(purchase)
		if err != nil || !reflect.DeepEqual(got.Holdings(), tc.want) || purchase.Quantity(tc.id) != 29 || base.Quantity("A") != 10 {
			t.Fatalf("purchase %s: %v, %v", tc.id, got.Holdings(), err)
		}
	}
	var empty Portfolio
	if got, err := empty.WithAdded(base); err != nil || !reflect.DeepEqual(got.Holdings(), base.Holdings()) {
		t.Fatalf("adding to the zero value: %v, %v", got.Holdings(), err)
	}
	if got := newPortfolio(nil); got.Len() != 0 {
		t.Fatalf("expected empty construction: %v", got)
	}
}

func TestPortfolioErrors(t *testing.T) {
	for _, holdings := range []map[string]int64{{" ": 1}, {"A": 0}, {"B": -1}} {
		p, err := NewPortfolio(holdings)
		if p.Len() != 0 || !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("accepted %v: %v, %v", holdings, p, err)
		}
	}
	base, _ := NewPortfolio(map[string]int64{"A": math.MaxInt64})
	buy, _ := NewPortfolio(map[string]int64{"A": 1})
	got, err := base.WithAdded(buy)
	if !errors.Is(err, ErrOverflow) || got.Len() != 0 || base.Quantity("A") != math.MaxInt64 || buy.Quantity("A") != 1 {
		t.Fatalf("overflow returned %v, %v", got, err)
	}
}
