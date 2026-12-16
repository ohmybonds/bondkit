package cashflow

import (
	"cmp"
	"errors"
	"slices"
	"strings"

	"github.com/ohmybonds/bondkit/bond"
)

// ErrInvalidRequest indicates an invalid request field or inconsistent input.
var ErrInvalidRequest = errors.New("invalid request")

// ErrOverflow indicates that a monetary result is outside the int64 range.
var ErrOverflow = bond.ErrOverflow

// Error identifies the error class and field, with an issue ID and date when available.
// Inspect the error with errors.As. Problem and Error() are human-readable text.
type Error struct {
	Kind    error
	Field   string
	BondID  string
	Date    bond.Date
	Problem string
}

func (e *Error) Error() string {
	detail := bond.ValidationError{Field: e.Field, BondID: e.BondID, Date: e.Date, Problem: e.Problem}
	return e.Kind.Error() + ": " + detail.Error()
}

// Unwrap returns the error class for errors.Is.
func (e *Error) Unwrap() error { return e.Kind }

// Calculate builds the cash-flow calendar for the inclusive request period.
// It preserves known amounts and reports coverage gaps in the result.
// On invalid input or overflow it returns a zero Flow and an error.
// Calculate does not modify the request or any referenced input.
func Calculate(req Request) (Flow, error) {
	// Canonical issue order keeps diagnostics independent of the input order.
	req.Positions = slices.Clone(req.Positions)
	slices.SortFunc(req.Positions, func(a, b bond.Position) int {
		return cmp.Compare(a.Bond.ID, b.Bond.ID)
	})
	if err := validate(req); err != nil {
		return Flow{}, err
	}
	flow := Flow{Period: req.Period, Months: calendar(req.Period)}
	for _, position := range req.Positions {
		for _, event := range position.Bond.Events {
			if event.Date.Compare(req.AsOf) < 0 || !req.Period.Contains(event.Date) {
				continue
			}
			payment := Payment{
				Source: SourceExpected, BondID: position.Bond.ID,
				Date: event.Date, Type: event.Type, Quantity: position.Quantity,
			}
			if event.AmountPerBond != nil {
				n, err := event.AmountPerBond.Mul(position.Quantity)
				if err != nil {
					return Flow{}, overflow("Positions.Bond.Events.AmountPerBond", payment)
				}
				payment.Amount = &n
			}
			month := &flow.Months[monthOffset(req.Period.From, payment.Date)]
			month.Payments = append(month.Payments, payment)
		}
	}
	if req.History != nil {
		for _, receipt := range req.History.Receipts {
			if req.Period.Contains(receipt.Date) {
				n := receipt.Amount
				month := &flow.Months[monthOffset(req.Period.From, receipt.Date)]
				month.Payments = append(month.Payments, Payment{
					Source: SourceReceived, BondID: receipt.BondID, Date: receipt.Date,
					Type: receipt.Type, Amount: &n,
				})
			}
		}
	}
	for i := range flow.Months {
		month := &flow.Months[i]
		slices.SortFunc(month.Payments, comparePayments)
		for _, payment := range month.Payments {
			if err := flow.sumPayment(month, payment); err != nil {
				return Flow{}, err
			}
		}
	}
	flow.checkCoverage(req)
	flow.CouponStats = flow.couponStats()
	return flow, nil
}

func validate(req Request) error {
	if !req.AsOf.Valid() {
		return invalid("AsOf", "", req.AsOf, "a valid valuation date is required")
	}
	if !req.Period.Valid() {
		return invalid("Period", "", bond.Date{}, "invalid period bounds")
	}
	for i, p := range req.Positions {
		if i+1 < len(req.Positions) && p.Bond.ID == req.Positions[i+1].Bond.ID {
			return invalid("Positions.Bond.ID", p.Bond.ID, bond.Date{}, "duplicate issue ID")
		}
		if err := p.Bond.Validate(); err != nil {
			var detail *bond.ValidationError
			if errors.As(err, &detail) {
				return invalid("Positions.Bond."+detail.Field, detail.BondID, detail.Date, detail.Problem)
			}
			return invalid("Positions.Bond", p.Bond.ID, bond.Date{}, err.Error())
		}
		if p.Quantity <= 0 {
			return invalid("Positions.Quantity", p.Bond.ID, bond.Date{}, "quantity must be positive")
		}
	}
	return validateHistory(req.History, req.AsOf)
}

func invalid(field, id string, date bond.Date, problem string) *Error {
	return &Error{Kind: ErrInvalidRequest, Field: field, BondID: id, Date: date, Problem: problem}
}

func calendar(period bond.Period) []Month {
	months := make([]Month, 0, monthOffset(period.From, period.To)+1)
	for start := period.From; ; {
		full, _ := bond.CalendarMonths(start, 1)
		current := bond.Period{From: start, To: earlier(full.To, period.To)}
		months = append(months, Month{Period: current, PartialPeriod: current != full})
		if current.To == period.To {
			return months
		}
		start = full.To.AddDays(1)
	}
}

func monthOffset(from, to bond.Date) int {
	return (to.Year()-from.Year())*12 + int(to.Month()-from.Month())
}

func earlier(a, b bond.Date) bond.Date {
	if a.Compare(b) < 0 {
		return a
	}
	return b
}

func comparePayments(a, b Payment) int {
	if c := a.Date.Compare(b.Date); c != 0 {
		return c
	}
	if c := cmp.Compare(a.BondID, b.BondID); c != 0 {
		return c
	}
	return cmp.Compare(a.Type, b.Type)
}

func (f *Flow) sumPayment(m *Month, p Payment) error {
	if p.Amount == nil {
		return nil
	}
	monthSource, flowSource := &m.Expected, &f.Expected
	if p.Source == SourceReceived {
		monthSource, flowSource = &m.Received, &f.Received
	}
	for _, totals := range []struct {
		field string
		value *Totals
	}{
		{"Months.Combined.Total", &m.Combined},
		{"Combined.Total", &f.Combined},
		{"Months.Totals.Total", monthSource},
		{"Totals.Total", flowSource},
	} {
		if err := totals.value.add(p.Type, *p.Amount); err != nil {
			return overflow(totals.field, p)
		}
	}
	return nil
}

func (t *Totals) add(kind bond.PaymentType, n bond.Money) error {
	sum, err := t.Total.Add(n)
	if err != nil {
		return err
	}
	var subtotal *bond.Money
	switch kind {
	case bond.Coupon:
		subtotal = &t.Coupons
	case bond.Amortization:
		subtotal = &t.Amortization
	case bond.Redemption:
		subtotal = &t.Redemptions
	}
	kindSum, err := subtotal.Add(n)
	if err != nil {
		return err
	}
	*subtotal = kindSum
	t.Total = sum
	return nil
}

func overflow(field string, p Payment) *Error {
	return &Error{Kind: ErrOverflow, Field: field, BondID: p.BondID, Date: p.Date, Problem: "amount exceeds the int64 range"}
}

func validateHistory(history *History, asOf bond.Date) error {
	if history == nil {
		return nil
	}
	if history.Coverage != nil && !history.Coverage.Valid() {
		return invalid("History.Coverage", "", bond.Date{}, "invalid coverage bounds")
	}
	type receiptKey struct {
		id   string
		date bond.Date
		kind bond.PaymentType
	}
	seen := make(map[receiptKey]struct{}, len(history.Receipts))
	for _, r := range history.Receipts {
		switch {
		case strings.TrimSpace(r.BondID) == "":
			return invalid("History.Receipts.BondID", "", r.Date, "missing issue ID")
		case !r.Date.Valid() || r.Date.Compare(asOf) >= 0:
			return invalid("History.Receipts.Date", r.BondID, r.Date, "receipt date must be valid and precede the valuation date")
		case !r.Type.Valid():
			return invalid("History.Receipts.Type", r.BondID, r.Date, "unknown payment type")
		case r.Amount < 0:
			return invalid("History.Receipts.Amount", r.BondID, r.Date, "negative receipt amount")
		}
		key := receiptKey{r.BondID, r.Date, r.Type}
		if _, ok := seen[key]; ok {
			return invalid("History.Receipts", r.BondID, r.Date, "duplicate receipt with the same issue, date, and type")
		}
		seen[key] = struct{}{}
	}
	return nil
}

func (f *Flow) couponStats() CouponStats {
	first := f.Months[0]
	initial := CouponMonth{Period: first.Period, PartialPeriod: first.PartialPeriod, Amount: first.Combined.Coupons}
	avg, _ := f.Combined.Coupons.Average(int64(len(f.Months)))
	stats := CouponStats{Complete: f.Complete, Average: avg, Min: initial, Max: initial}
	for _, m := range f.Months[1:] {
		current := CouponMonth{Period: m.Period, PartialPeriod: m.PartialPeriod, Amount: m.Combined.Coupons}
		if current.Amount < stats.Min.Amount {
			stats.Min = current
		}
		if current.Amount > stats.Max.Amount {
			stats.Max = current
		}
	}
	return stats
}
