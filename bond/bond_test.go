package bond

import (
	"errors"
	"testing"
	"time"
)

func TestBondValidation(t *testing.T) {
	coupon, _ := NewDate(2028, time.January, 10)
	maturity, _ := NewDate(2028, time.February, 10)
	after, _ := NewDate(2028, time.February, 11)
	var zero Money
	known := Event{Date: coupon, Type: Coupon, AmountPerBond: &zero}
	unknown := Event{Date: coupon, Type: Coupon}
	for _, tt := range []struct {
		name, currency, field string
		events                []Event
		date                  Date
	}{
		{name: "known zero", currency: "RUB", events: []Event{known}},
		{name: "unknown amount", currency: "RUB", events: []Event{unknown}},
		{name: "different payment types", currency: "RUB", events: []Event{known, {Date: coupon, Type: Amortization}}},
		{name: "currency", currency: "USD", field: "Currency"},
		{name: "duplicate", currency: "RUB", field: "Events", events: []Event{known, unknown}, date: coupon},
		{name: "amortization at maturity", currency: "RUB", field: "Events.Type", events: []Event{{Date: maturity, Type: Amortization}}, date: maturity},
		{name: "redemption before maturity", currency: "RUB", field: "Events.Type", events: []Event{{Date: coupon, Type: Redemption}}, date: coupon},
		{name: "event after maturity", currency: "RUB", field: "Events.Date", events: []Event{{Date: after, Type: Coupon}}, date: after},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := Bond{ID: "TEST", Currency: tt.currency, Maturity: maturity, Events: tt.events}
			err := b.Validate()
			if tt.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var detail *ValidationError
			if !errors.As(err, &detail) || detail.Field != tt.field || detail.Date != tt.date {
				t.Fatalf("expected error in %s on %v, got %v", tt.field, tt.date, err)
			}
		})
	}
}
