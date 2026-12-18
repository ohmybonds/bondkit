package bondkit

// Granularity sets the calendar detail in a calculation. The zero value is Monthly.
type Granularity uint8

const (
	Monthly   Granularity = iota // Calendar months.
	Daily                        // Individual civil days.
	Weekly                       // Monday through Sunday weeks.
	Quarterly                    // Calendar quarters.
	Yearly                       // Calendar years.
	TotalOnly                    // Totals and warnings without intervals or line items.
)

// Params supplies the inclusive range and requested calendar detail.
type Params struct {
	Period      Period
	Granularity Granularity
}

// Interval reports the known amount and data completeness for an inclusive bucket.
// PartialPeriod indicates clipping by the requested period.
type Interval struct {
	Period                  Period
	Amount                  Money
	PartialPeriod, Complete bool
}

// Series contains ordered intervals and completeness for a single measure.
// In TotalOnly mode Intervals is nil and Complete still describes the period.
type Series struct {
	Period      Period
	Granularity Granularity
	Intervals   []Interval
	Complete    bool
}
