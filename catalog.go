package bondkit

import (
	"cmp"
	"slices"
	"strings"
)

// PaymentType classifies a cash payment.
type PaymentType string

const (
	PaymentCoupon       PaymentType = "coupon"       // Coupon payment.
	PaymentAmortization PaymentType = "amortization" // Interim principal repayment.
	PaymentRedemption   PaymentType = "redemption"   // Final principal repayment.
)

// Valid reports whether t is a supported payment type.
func (t PaymentType) Valid() bool {
	return t == PaymentCoupon || t == PaymentAmortization || t == PaymentRedemption
}

// Coupon is a coupon payment per bond. AccrualStart is inclusive and AccrualEnd
// is exclusive. Leave both dates zero for a payment-only coupon.
type Coupon struct {
	AccrualStart, AccrualEnd Date
	PaymentDate              Date
	Amount                   *Money // Kopecks per bond. Nil indicates an unknown amount.
}

// Repayment is an interim or final principal payment per bond.
type Repayment struct {
	PaymentDate Date
	Type        PaymentType
	Amount      *Money // Kopecks per bond. Nil indicates an unknown amount.
}

// Bond identifies a RUB bond issue and carries its supplied schedules.
type Bond struct {
	ID, Currency    string
	Maturity        Date
	Coupons         []Coupon
	Repayments      []Repayment
	PaymentCoverage *Period // Dates confirmed complete. Nil means unconfirmed.
}

// Catalog is an immutable snapshot of schedules by issue ID. Its zero value is empty.
type Catalog struct {
	issues map[string]Bond
}

// NewCatalog validates and copies issues and their schedules.
func NewCatalog(issues []Bond) (Catalog, error) {
	ordered := slices.Clone(issues)
	slices.SortFunc(ordered, func(a, b Bond) int { return cmp.Compare(a.ID, b.ID) })
	result := Catalog{issues: make(map[string]Bond, len(issues))}
	for i, issue := range ordered {
		if i+1 < len(ordered) && issue.ID == ordered[i+1].ID {
			return Catalog{}, issue.invalid("ID", Date{}, "duplicate issue ID")
		}
		issue = cloneBond(issue)
		issue.sortPayments()
		if err := issue.validate(); err != nil {
			return Catalog{}, err
		}
		result.issues[issue.ID] = issue
	}
	return result, nil
}

// Get returns an independent copy of the issue, if present.
func (c Catalog) Get(id string) (Bond, bool) {
	issue, ok := c.issues[id]
	if !ok {
		return Bond{}, false
	}
	return cloneBond(issue), true
}

// Contains reports whether the catalog contains the issue.
func (c Catalog) Contains(id string) bool {
	_, ok := c.issues[id]
	return ok
}

// Len returns the number of issues.
func (c Catalog) Len() int { return len(c.issues) }

func cloneBond(b Bond) Bond {
	b.Coupons = slices.Clone(b.Coupons)
	for i, c := range b.Coupons {
		if c.Amount != nil {
			b.Coupons[i].Amount = Amount(*c.Amount)
		}
	}
	b.Repayments = slices.Clone(b.Repayments)
	for i, r := range b.Repayments {
		if r.Amount != nil {
			b.Repayments[i].Amount = Amount(*r.Amount)
		}
	}
	if b.PaymentCoverage != nil {
		p := *b.PaymentCoverage
		b.PaymentCoverage = &p
	}
	return b
}

// Validate checks an issue and its supplied schedules without changing them.
func (b Bond) Validate() error {
	b.Coupons = slices.Clone(b.Coupons)
	b.Repayments = slices.Clone(b.Repayments)
	b.sortPayments()
	return b.validate()
}

func (b Bond) sortPayments() {
	slices.SortFunc(b.Coupons, func(a, b Coupon) int {
		return a.PaymentDate.Compare(b.PaymentDate)
	})
	slices.SortFunc(b.Repayments, func(a, b Repayment) int {
		return cmp.Or(a.PaymentDate.Compare(b.PaymentDate), cmp.Compare(a.Type, b.Type))
	})
}

func (b Bond) invalid(field string, date Date, problem string) error {
	return &ValidationError{Field: field, BondID: b.ID, Date: date, Problem: problem}
}

func (b Bond) validate() error {
	switch {
	case strings.TrimSpace(b.ID) == "":
		return b.invalid("ID", Date{}, "missing issue ID")
	case b.Currency != "RUB":
		return b.invalid("Currency", Date{}, "currency must be RUB")
	case !b.Maturity.Valid():
		return b.invalid("Maturity", b.Maturity, "invalid maturity date")
	case b.PaymentCoverage != nil && !b.PaymentCoverage.Valid():
		return b.invalid("PaymentCoverage", Date{}, "invalid coverage bounds")
	}

	var accruals []Coupon
	for i, c := range b.Coupons {
		date := c.PaymentDate
		switch {
		case !date.Valid():
			return b.invalid("Coupons.PaymentDate", date, "invalid payment date")
		case i+1 < len(b.Coupons) && date == b.Coupons[i+1].PaymentDate:
			return b.invalid("Coupons.PaymentDate", date, "duplicate coupon payment date")
		case c.Amount != nil && *c.Amount < 0:
			return b.invalid("Coupons.Amount", date, "negative coupon amount")
		case c.AccrualStart == (Date{}) && c.AccrualEnd == (Date{}):
			continue
		case !c.AccrualStart.Valid() || !c.AccrualEnd.Valid() ||
			c.AccrualStart.Compare(c.AccrualEnd) >= 0 || c.AccrualEnd.Compare(b.Maturity) > 0:
			return b.invalid("Coupons.Accrual", date, "accrual bounds must define a positive period ending by maturity")
		}
		accruals = append(accruals, c)
	}
	slices.SortFunc(accruals, func(a, b Coupon) int {
		return cmp.Or(a.AccrualStart.Compare(b.AccrualStart), a.PaymentDate.Compare(b.PaymentDate))
	})
	for i := 1; i < len(accruals); i++ {
		if accruals[i].AccrualStart.Compare(accruals[i-1].AccrualEnd) < 0 {
			return b.invalid("Coupons.Accrual", accruals[i].PaymentDate, "overlapping coupon periods")
		}
	}

	hasRedemption := false
	for i, r := range b.Repayments {
		date := r.PaymentDate
		switch {
		case !date.Valid():
			return b.invalid("Repayments.PaymentDate", date, "invalid payment date")
		case i+1 < len(b.Repayments) && date == b.Repayments[i+1].PaymentDate && r.Type == b.Repayments[i+1].Type:
			return b.invalid("Repayments.PaymentDate", date, "duplicate repayment date and type")
		case r.Type == PaymentAmortization && date.Compare(b.Maturity) >= 0:
			return b.invalid("Repayments.Type", date, "amortization must precede maturity")
		case r.Type == PaymentRedemption && date.Compare(b.Maturity) < 0:
			return b.invalid("Repayments.Type", date, "redemption must occur on or after maturity")
		case r.Type == PaymentRedemption && hasRedemption:
			return b.invalid("Repayments.Type", date, "multiple final redemptions")
		case r.Type != PaymentAmortization && r.Type != PaymentRedemption:
			return b.invalid("Repayments.Type", date, "invalid repayment type")
		case r.Amount != nil && *r.Amount < 0:
			return b.invalid("Repayments.Amount", date, "negative repayment amount")
		}
		hasRedemption = hasRedemption || r.Type == PaymentRedemption
	}
	return nil
}
