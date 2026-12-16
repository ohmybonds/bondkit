package cashflow

import (
	"cmp"
	"slices"

	"github.com/ohmybonds/bondkit/bond"
)

func (f *Flow) checkCoverage(req Request) {
	if req.Period.From.Compare(req.AsOf) < 0 {
		past := bond.Period{From: req.Period.From, To: earlier(req.Period.To, req.AsOf.AddDays(-1))}
		var coverage *bond.Period
		if req.History != nil {
			coverage = req.History.Coverage
		}
		f.addGaps(past, coverage, HistoryGap, "")
	}

	start := req.Period.From
	if start.Compare(req.AsOf) < 0 {
		start = req.AsOf
	}
	for _, pos := range req.Positions {
		issue := pos.Bond
		future := bond.Period{From: start, To: earlier(req.Period.To, issue.Maturity)}
		if !future.Valid() {
			continue
		}
		f.addGaps(future, issue.Coverage, ScheduleGap, issue.ID)
		if future.To == issue.Maturity && !slices.ContainsFunc(issue.Events, func(e bond.Event) bool {
			return e.Type == bond.Redemption
		}) {
			f.warn(MissingRedemption, issue.ID, issue.Maturity, issue.Maturity, bond.Redemption)
		}
	}

	for i := range f.Months {
		f.Months[i].Complete = true
		for _, payment := range f.Months[i].Payments {
			if payment.Amount == nil {
				f.warn(UnknownAmount, payment.BondID, payment.Date, payment.Date, payment.Type)
			}
		}
	}
	slices.SortFunc(f.Warnings, compareWarnings)
	f.Complete = len(f.Warnings) == 0
	for _, warning := range f.Warnings {
		first := monthOffset(f.Period.From, warning.Period.From)
		last := monthOffset(f.Period.From, warning.Period.To)
		for i := first; i <= last; i++ {
			f.Months[i].Complete = false
		}
	}
}

func (f *Flow) addGaps(p bond.Period, coverage *bond.Period, code WarningCode, id string) {
	if coverage == nil || coverage.To.Compare(p.From) < 0 || coverage.From.Compare(p.To) > 0 {
		f.warn(code, id, p.From, p.To, "")
		return
	}
	if p.From.Compare(coverage.From) < 0 {
		f.warn(code, id, p.From, coverage.From.AddDays(-1), "")
	}
	if coverage.To.Compare(p.To) < 0 {
		f.warn(code, id, coverage.To.AddDays(1), p.To, "")
	}
}

func (f *Flow) warn(code WarningCode, id string, from, to bond.Date, paymentType bond.PaymentType) {
	f.Warnings = append(f.Warnings, Warning{
		Code: code, BondID: id, Period: bond.Period{From: from, To: to}, PaymentType: paymentType,
	})
}

func compareWarnings(a, b Warning) int {
	if c := a.Period.From.Compare(b.Period.From); c != 0 {
		return c
	}
	if c := cmp.Compare(a.BondID, b.BondID); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Code, b.Code); c != 0 {
		return c
	}
	return cmp.Compare(a.PaymentType, b.PaymentType)
}
