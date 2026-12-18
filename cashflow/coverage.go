package cashflow

import (
	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/internal/calc"
)

func (r *Result) checkCoverage(id string, latest kit.Date, coverage *kit.Period) {
	active, ok := calc.Overlap(r.Period, kit.Period{From: r.Period.From, To: latest})
	if !ok {
		return
	}
	if coverage == nil {
		r.warn(kit.ScheduleGap, id, "", active.From, active.To)
		return
	}
	confirmed, ok := calc.Overlap(active, *coverage)
	if !ok {
		r.warn(kit.ScheduleGap, id, "", active.From, active.To)
		return
	}
	if active.From.Compare(confirmed.From) < 0 {
		r.warn(kit.ScheduleGap, id, "", active.From, confirmed.From.AddDays(-1))
	}
	if confirmed.To.Compare(active.To) < 0 {
		r.warn(kit.ScheduleGap, id, "", confirmed.To.AddDays(1), active.To)
	}
}

func (r *Result) warn(code kit.WarningCode, id string, kind kit.PaymentType, from, to kit.Date) {
	r.Warnings = append(r.Warnings, kit.Warning{
		Code: code, BondID: id, PaymentType: kind, Period: kit.Period{From: from, To: to},
	})
}
