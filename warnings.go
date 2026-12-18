package bondkit

// WarningCode identifies a reason for incomplete calculation data.
type WarningCode string

const (
	MissingIssue      WarningCode = "missing_issue"      // A held issue is absent from the catalog.
	ScheduleGap       WarningCode = "schedule_gap"       // Payment dates are unconfirmed.
	MissingRedemption WarningCode = "missing_redemption" // The final repayment is absent.
	AccrualGap        WarningCode = "accrual_gap"        // Coupon periods do not cover the span.
	UnknownAmount     WarningCode = "unknown_amount"     // A supplied amount is unknown.
)

// Warning identifies incomplete data for an issue and inclusive period.
// PaymentType is empty when every payment type is affected.
type Warning struct {
	Code        WarningCode
	BondID      string
	Period      Period
	PaymentType PaymentType
}
