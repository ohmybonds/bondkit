// Package cashflow calculates a portfolio cash-flow calendar from supplied RUB bond payments.
package cashflow

import "github.com/ohmybonds/bondkit/bond"

// Request describes portfolio holdings, calculation dates, and available history.
type Request struct {
	// AsOf is the start of the valuation date. Earlier dates use actual receipts.
	// AsOf and later dates use scheduled payments.
	AsOf      bond.Date
	Period    bond.Period
	Positions []bond.Position
	History   *History
}

// History holds actual receipts, including those from closed positions.
type History struct {
	Receipts []Receipt
	Coverage *bond.Period // Period for which receipts are confirmed complete. Nil means unconfirmed.
}

// Receipt is an actual cash credit for a bond issue.
type Receipt struct {
	BondID string
	Date   bond.Date
	Type   bond.PaymentType
	Amount bond.Money // Total credited amount in kopecks.
}

// Source identifies a payment as actual or forecast.
type Source string

const (
	SourceReceived Source = "received" // Actual receipt.
	SourceExpected Source = "expected" // Forecast from the schedule.
)

// Payment is an actual or forecast cash-flow line item.
type Payment struct {
	Source   Source
	BondID   string
	Date     bond.Date
	Type     bond.PaymentType
	Quantity int64       // Number of whole bonds for a forecast. Zero for an actual receipt.
	Amount   *bond.Money // Total for the position in kopecks. Nil indicates an unknown amount.
}

// Totals holds known cash amounts in kopecks.
type Totals struct {
	Coupons      bond.Money
	Amortization bond.Money
	Redemptions  bond.Money
	Total        bond.Money
}

// WarningCode identifies a reason for incomplete data.
type WarningCode string

const (
	UnknownAmount     WarningCode = "unknown_amount"     // Known payment date with an unknown amount.
	ScheduleGap       WarningCode = "schedule_gap"       // Unconfirmed schedule coverage.
	HistoryGap        WarningCode = "history_gap"        // Unconfirmed receipt history coverage.
	MissingRedemption WarningCode = "missing_redemption" // Final redemption event is missing.
)

// Warning describes incomplete data over an inclusive period.
type Warning struct {
	Code   WarningCode
	BondID string // Empty for a warning that applies to all history.
	Period bond.Period
	// PaymentType identifies the payment for UnknownAmount and is bond.Redemption
	// for MissingRedemption. It is the empty string for ScheduleGap and HistoryGap.
	PaymentType bond.PaymentType
}

// Month contains payments and totals for the portion of a calendar month in the request.
type Month struct {
	Period                       bond.Period
	PartialPeriod                bool
	Complete                     bool
	Received, Expected, Combined Totals
	Payments                     []Payment
}

// CouponMonth identifies a month with the minimum or maximum known coupon total.
type CouponMonth struct {
	Period        bond.Period
	PartialPeriod bool
	Amount        bond.Money
}

// CouponStats summarizes known coupon payments across all months, including partial and empty ones.
type CouponStats struct {
	Complete bool
	Average  bond.Money
	Min, Max CouponMonth
}

// Flow contains the calendar, totals, and warnings for the entire requested period.
type Flow struct {
	Period                       bond.Period
	Complete                     bool
	Months                       []Month
	Received, Expected, Combined Totals
	CouponStats                  CouponStats
	Warnings                     []Warning
}
