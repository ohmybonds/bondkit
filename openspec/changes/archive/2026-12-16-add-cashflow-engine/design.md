# Design

## Context

The first version of `github.com/ohmybonds/bondkit` provides a local Go calculation for a single bond or a portfolio. A source may know a payment date before the amount is announced. The adapter must preserve that distinction when normalizing input.

## Goals / Non-Goals

- Reproduce the same calendar on any machine from the same snapshot, without clocks or external services.
- Separate per-bond contract amounts, actual cash credited to the position, and calculated cash flow.
- Leave identity resolution, market data, accrued interest, tax rules, settlement, trading calendars, and entitlement to the caller. Portfolio comparison and purchase selection are separate work.

## Decisions

### Public packages

`bond` defines `Money`, `Date`, `Period`, `CalendarMonths`, `CalendarYear`, `Bond`, `Position`, `Event`, and `PaymentType`. `cashflow.Calculate(Request) (Flow, error)` takes an `AsOf` date, period, positions, and optional `History`. Its `Flow` includes `Month`, `Payment`, `Totals`, `CouponStats`, and `Warning` values. Both packages build with Go 1.23 and the standard library. The calculation is stateless.

### Amounts and payments

`Money` is an `int64` number of kopecks. The caller normalizes currencies to `RUB` and converts exact decimals before calling the library. Check addition and multiplication for overflow. Divide the coupon total using quotient and remainder so rounding a half-kopeck upward cannot overflow an intermediate sum.

A position holds a stable issue ID and a positive whole-bond quantity. Aggregate purchases of the same issue before calling the library. The schedule uses `Event{Date, Type, AmountPerBond}` for coupons, interim principal repayments, and final redemption. A pointer distinguishes unknown amounts from confirmed zero. Use the supplied coupon after amortization, since a rate applied to the original principal can overstate later coupons.

Allow one event per issue, date, and type. A coupon can coincide with a principal repayment. Amortization is allowed before maturity and final redemption on the maturity date. Missing final redemption in the forecast is a gap. Do not synthesize a face-value payment. Reject duplicates, inconsistent payment types, and payments after maturity.

### Dates and source boundary

Use validated civil dates without a time zone. `Period{From, To}` includes both ends. `CalendarMonths` starts on the first of the valuation month and counts a positive number of months. `CalendarYear` spans January through December.

`AsOf` is the start of the day. Dates strictly before it use actual credits, while the day itself begins the forecast. Both parts are clipped to the request period. A receipt records the issue, credit date, type, and total amount, including for closed positions. Combine partial credits with the same key before passing them in. A receipt dated on or after `AsOf` is invalid. Confirmed historical coverage with no receipts means zero.

Return all intersecting months with clipped bounds. `PartialPeriod` and `Complete` describe calendar length and source coverage independently. Give each month equal weight in statistics.

### Coverage and errors

A single confirmed date interval can be supplied for each schedule and for history. A known date with unknown amount is represented by an event without an amount. For unknown dates, the caller must narrow the confirmed interval. Known events outside coverage still contribute if in scope. Check schedule coverage only from the forecast start through the earlier of maturity or the period end. Check history only for past dates.

Return known totals with `unknown_amount`, `schedule_gap`, `history_gap`, or `missing_redemption` warnings as appropriate. Mark the affected months and flow incomplete. Unknown amounts stay absent in details. Malformed input and overflow return a zero flow with a classifiable error carrying the field, issue, and date when available.

### Aggregation and reproducibility

Validate input before assembling the calendar. Retain the source, issue, date, type, position amount, and forecast quantity per line item. Return `Received`, `Expected`, and `Combined` totals by month and for the full period. Include coupons, amortization, redemptions, and the total in each set.

Calculate statistics using combined coupon payments only and select the earliest month on ties. Sort payments by date, issue ID, and type, and warnings by interval start, issue ID, and code. Leave input unchanged. Four bonds with a 3,441-kopeck coupon and 25,000-kopeck interim repayment per bond yield 13,764 + 100,000 = 113,764 kopecks on that date.

## Risks / Trade-offs

- Partial source data can leave gaps even when some events are known. Examples show how to read known sums alongside a coverage warning.
- A recent purchase can overstate a forecast unless the caller filters payments by entitlement. Past actuals are independent of current holdings.
- Comparisons across periods can be misleading if some months are clipped. Results expose both exact bounds and coverage.

## Migration Plan

This is the first version. Validate the standalone module and its fictional fixtures before integrating it elsewhere. Existing applications can compare results with their own calculations before adopting the module.
