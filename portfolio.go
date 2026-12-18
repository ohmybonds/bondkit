package bondkit

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// Portfolio is an immutable composition of whole bonds by issue ID.
// Its zero value is empty.
type Portfolio struct {
	holdings map[string]int64
}

// NewPortfolio validates and copies holdings independently of any catalog.
func NewPortfolio(holdings map[string]int64) (Portfolio, error) {
	for _, id := range slices.Sorted(maps.Keys(holdings)) {
		switch {
		case strings.TrimSpace(id) == "":
			return Portfolio{}, &ValidationError{Field: "Holdings.ID", Problem: "missing issue ID"}
		case holdings[id] <= 0:
			return Portfolio{}, &ValidationError{Field: "Holdings.Quantity", BondID: id, Problem: "quantity must be positive"}
		}
	}
	return Portfolio{holdings: maps.Clone(holdings)}, nil
}

// Holdings returns an independent copy of the quantities by issue ID.
func (p Portfolio) Holdings() map[string]int64 { return maps.Clone(p.holdings) }

// Quantity returns the number of bonds held, or zero for an absent issue.
func (p Portfolio) Quantity(id string) int64 { return p.holdings[id] }

// Contains reports whether the portfolio holds this issue.
func (p Portfolio) Contains(id string) bool { return p.Quantity(id) > 0 }

// Len returns the number of held issues.
func (p Portfolio) Len() int { return len(p.holdings) }

// WithAdded returns the sum of both portfolios without changing either operand.
// An overflowing quantity causes an error and a zero Portfolio.
func (p Portfolio) WithAdded(other Portfolio) (Portfolio, error) {
	holdings := make(map[string]int64, len(p.holdings))
	maps.Copy(holdings, p.holdings)
	for _, id := range slices.Sorted(maps.Keys(other.holdings)) {
		n := other.holdings[id]
		if n > math.MaxInt64-holdings[id] {
			return Portfolio{}, fmt.Errorf("Holdings.Quantity (issue %q): %w", id, ErrOverflow)
		}
		holdings[id] += n
	}
	return Portfolio{holdings: holdings}, nil
}
