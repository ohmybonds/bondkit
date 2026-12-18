package bondkit

import (
	"errors"
	"reflect"
	"testing"
)

func TestCatalogSnapshots(t *testing.T) {
	start, maturity, settlement := MustDate("2027-01-01"), MustDate("2027-02-01"), MustDate("2027-02-03")
	coverage := Period{start, settlement}
	input := []Bond{{
		ID: "A", Currency: "RUB", Maturity: maturity, PaymentCoverage: &coverage,
		Coupons: []Coupon{
			{AccrualStart: start, AccrualEnd: maturity, PaymentDate: settlement, Amount: Amount(0)},
			{PaymentDate: start},
		},
		Repayments: []Repayment{{PaymentDate: settlement, Type: PaymentRedemption, Amount: Amount(100)}},
	}}
	c, err := NewCatalog(input)
	if err != nil {
		t.Fatal(err)
	}
	first, found := c.Get("A")
	if !found || !c.Contains("A") || c.Len() != 1 || c.Contains("B") {
		t.Fatalf("unexpected catalog membership: %v", found)
	}
	want := Bond{
		ID: "A", Currency: "RUB", Maturity: maturity, PaymentCoverage: &Period{start, settlement},
		Coupons: []Coupon{{PaymentDate: start}, {
			AccrualStart: start, AccrualEnd: maturity, PaymentDate: settlement, Amount: Amount(0),
		}},
		Repayments: []Repayment{{PaymentDate: settlement, Type: PaymentRedemption, Amount: Amount(100)}},
	}
	*input[0].Coupons[0].Amount = 7
	input[0].Coupons[1] = Coupon{}
	*input[0].Repayments[0].Amount = 22
	coverage.To = start
	*first.Coupons[1].Amount = 9
	*first.Repayments[0].Amount = 12
	first.Coupons[0] = Coupon{}
	first.Repayments[0].PaymentDate = start
	first.PaymentCoverage.From = settlement
	second, _ := c.Get("A")
	if !reflect.DeepEqual(second, want) {
		t.Fatalf("catalog changed: %+v", second)
	}
	if missing, found := c.Get("B"); found || !reflect.DeepEqual(missing, Bond{}) {
		t.Fatalf("unexpected lookup: %+v, %t", missing, found)
	}
}

func TestCatalogValidation(t *testing.T) {
	jan, feb, mar := MustDate("2027-01-01"), MustDate("2027-02-01"), MustDate("2027-03-01")
	for _, tc := range []struct {
		name, field string
		mutate      func(*Bond)
	}{
		{"currency", "Currency", func(b *Bond) { b.Currency = "USD" }},
		{"single bound", "Coupons.Accrual", func(b *Bond) { b.Coupons[0].AccrualEnd = Date{} }},
		{"nonpositive accrual length", "Coupons.Accrual", func(b *Bond) { b.Coupons[0].AccrualEnd = jan }},
		{"end after maturity", "Coupons.Accrual", func(b *Bond) { b.Coupons[0].AccrualEnd = mar.AddDays(1) }},
		{"duplicate coupon", "Coupons.PaymentDate", func(b *Bond) { b.Coupons[1].PaymentDate = feb }},
		{"overlap", "Coupons.Accrual", func(b *Bond) { b.Coupons[1].AccrualStart = feb.AddDays(-1) }},
		{"negative amount", "Coupons.Amount", func(b *Bond) { b.Coupons[0].Amount = Amount(-1) }},
		{"reversed coverage", "PaymentCoverage", func(b *Bond) { b.PaymentCoverage = &Period{mar, jan} }},
		{"amortization at maturity", "Repayments.Type", func(b *Bond) { b.Repayments[0].Type = PaymentAmortization }},
		{"redemption before maturity", "Repayments.Type", func(b *Bond) { b.Repayments[0].PaymentDate = feb }},
		{"second redemption", "Repayments.Type", func(b *Bond) {
			b.Repayments = append(b.Repayments, Repayment{PaymentDate: mar.AddDays(1), Type: PaymentRedemption})
		}},
		{"coupon as repayment", "Repayments.Type", func(b *Bond) { b.Repayments[0].Type = PaymentCoupon }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := Bond{ID: "A", Currency: "RUB", Maturity: mar,
				Coupons:    []Coupon{{jan, feb, feb, Amount(1)}, {feb, mar, mar, Amount(2)}},
				Repayments: []Repayment{{mar, PaymentRedemption, nil}}}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			tc.mutate(&b)
			c, err := NewCatalog([]Bond{b})
			var detail *ValidationError
			if c.Len() != 0 || !errors.Is(err, ErrInvalidInput) || !errors.As(err, &detail) ||
				detail.BondID != "A" || detail.Field != tc.field {
				t.Fatalf("expected field %s for A, got %v", tc.field, err)
			}
		})
	}
	b := Bond{ID: "A", Currency: "RUB", Maturity: mar}
	if _, err := NewCatalog([]Bond{b, b}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("duplicate issue: %v", err)
	}
}
