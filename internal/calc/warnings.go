package calc

import (
	"cmp"
	"maps"
	"slices"

	kit "github.com/ohmybonds/bondkit"
)

// VisitHoldings visits only resolved holdings in issue order and reports missing held IDs.
func VisitHoldings(p kit.Portfolio, c kit.Catalog, period kit.Period, visit func(kit.Bond, int64) error) ([]kit.Warning, error) {
	holdings := p.Holdings()
	var warnings []kit.Warning
	for _, id := range slices.Sorted(maps.Keys(holdings)) {
		b, ok := c.Get(id)
		if !ok {
			warnings = append(warnings, kit.Warning{Code: kit.MissingIssue, BondID: id, Period: period})
			continue
		}
		if err := visit(b, holdings[id]); err != nil {
			return nil, err
		}
	}
	return warnings, nil
}

// SortWarnings orders warnings independently of the input order.
func SortWarnings(warnings []kit.Warning) {
	slices.SortFunc(warnings, func(a, b kit.Warning) int {
		return cmp.Or(a.Period.From.Compare(b.Period.From), cmp.Compare(a.BondID, b.BondID),
			cmp.Compare(a.Code, b.Code), cmp.Compare(a.PaymentType, b.PaymentType),
			a.Period.To.Compare(b.Period.To))
	})
}

// ApplyWarnings propagates sorted warnings to a series. An empty kind includes all warnings.
func ApplyWarnings(series *kit.Series, warnings []kit.Warning, kind kit.PaymentType) {
	relevant := func(w kit.Warning) bool {
		return kind == "" || w.PaymentType == "" || w.PaymentType == kind
	}
	if !slices.ContainsFunc(warnings, relevant) {
		return
	}
	series.Complete = false
	var until kit.Date
	next := 0
	for i := range series.Intervals {
		interval := &series.Intervals[i]
		for next < len(warnings) && warnings[next].Period.From.Compare(interval.Period.To) <= 0 {
			w := warnings[next]
			if relevant(w) && w.Period.To.Compare(until) > 0 {
				until = w.Period.To
			}
			next++
		}
		if until.Compare(interval.Period.From) >= 0 {
			interval.Complete = false
		}
	}
}
