package bond

import (
	"fmt"
	"strings"
)

// PaymentType classifies a cash payment.
type PaymentType string

const (
	Coupon       PaymentType = "coupon"       // Coupon payment.
	Amortization PaymentType = "amortization" // Interim principal repayment.
	Redemption   PaymentType = "redemption"   // Final principal repayment.
)

// Valid reports whether t is a supported payment type.
func (t PaymentType) Valid() bool {
	return t == Coupon || t == Amortization || t == Redemption
}

// Event is a scheduled payment per bond.
type Event struct {
	Date          Date
	Type          PaymentType
	AmountPerBond *Money // Kopecks per bond. Nil indicates an unknown amount.
}

// Bond identifies a RUB bond issue and carries its supplied schedule.
type Bond struct {
	ID       string // Stable issue identifier.
	Currency string // The normalized currency code RUB.
	Maturity Date
	Events   []Event
	Coverage *Period // Period for which schedule dates are confirmed complete. Nil means unconfirmed.
}

// Position is the current holding of one bond issue.
type Position struct {
	Bond     Bond
	Quantity int64 // Positive number of whole bonds.
}

// ValidationError identifies an invalid bond field and the event date, when available.
type ValidationError struct {
	Field   string
	BondID  string
	Date    Date
	Problem string
}

func (e *ValidationError) Error() string {
	where := e.Field
	if e.BondID != "" {
		where += fmt.Sprintf(" (issue %q)", e.BondID)
	}
	if e.Date.Valid() {
		where += " " + e.Date.String()
	}
	return where + ": " + e.Problem
}

// Validate checks the issue fields and consistency of its payment schedule.
func (b Bond) Validate() error {
	invalid := func(field string, date Date, problem string) error {
		return &ValidationError{Field: field, BondID: b.ID, Date: date, Problem: problem}
	}
	switch {
	case strings.TrimSpace(b.ID) == "":
		return &ValidationError{Field: "ID", Problem: "missing issue ID"}
	case b.Currency != "RUB":
		return invalid("Currency", Date{}, "currency must be RUB")
	case !b.Maturity.Valid():
		return invalid("Maturity", b.Maturity, "invalid maturity date")
	case b.Coverage != nil && !b.Coverage.Valid():
		return invalid("Coverage", Date{}, "invalid coverage bounds")
	}
	type eventKey struct {
		date Date
		kind PaymentType
	}
	seen := make(map[eventKey]struct{}, len(b.Events))
	for _, event := range b.Events {
		date := event.Date
		switch {
		case !date.Valid() || date.Compare(b.Maturity) > 0:
			return invalid("Events.Date", date, "payment date must be valid and on or before maturity")
		case !event.Type.Valid():
			return invalid("Events.Type", date, "unknown payment type")
		case event.Type == Amortization && date == b.Maturity:
			return invalid("Events.Type", date, "amortization must precede maturity")
		case event.Type == Redemption && date != b.Maturity:
			return invalid("Events.Type", date, "redemption must occur on the maturity date")
		case event.AmountPerBond != nil && *event.AmountPerBond < 0:
			return invalid("Events.AmountPerBond", date, "negative payment amount")
		}
		key := eventKey{date, event.Type}
		if _, ok := seen[key]; ok {
			return invalid("Events", date, "duplicate payment with the same date and type")
		}
		seen[key] = struct{}{}
	}
	return nil
}
