# Bond cash flow

## Purpose

Calculate a reproducible calendar of RUB bond portfolio cash flows over a chosen period, showing coupon income, principal repayments, and source data gaps.

## Requirements

### Requirement: Standalone calculation from positions
The library SHALL accept a valuation date, period bounds, positions, and supplied schedules. It SHALL account for RUB payments from all bond types and multiply the per-bond amount by the number of bonds. For a given input, the result MUST be independent of network access, system time, machine time zone, and position order.

#### Scenario: Mixed portfolio
- **WHEN** two fixed-rate government bonds pay 1,235 kopecks each and three corporate bonds pay 410 kopecks each in one month
- **THEN** monthly coupon payments total 3,700 kopecks with line items of 2,470 and 1,230 kopecks
- **AND** reordering the positions with no network access produces the same ordered result

### Requirement: Calendar boundaries
The library SHALL include both period bounds, return every intersecting month in chronological order, including empty months, and mark clipped months. The period can include past and future dates. Partial calendar coverage and incomplete data MUST be distinguishable.

#### Scenario: Arbitrary period with an empty month
- **WHEN** the valuation date is January 15, 2028, the period is January 15 through March 10, and events occur on January 14 and 15 and March 10 and 11
- **THEN** only the January 15 and March 10 events are included
- **AND** January and March are partial, while February spans 29 days and has zero totals

#### Scenario: One day at year end
- **WHEN** both bounds and the valuation date are December 31, 2027
- **THEN** December contains only December 31 payments and January events are absent

#### Scenario: Twelve months including the current month
- **WHEN** a period of 12 calendar months including the current month is chosen on January 15, 2027
- **THEN** its bounds are January 1 and December 31, 2027, and the valuation date stays January 15

### Requirement: History and forecast
The valuation date SHALL mean the start of that day. Earlier dates MUST use only supplied actual receipts at their credited amounts. The valuation date and later dates SHALL use the provided schedule and current quantities. Missing historical coverage for the past part of the period MUST be reported.

#### Scenario: Mid-month purchase
- **WHEN** on January 15 the complete history records RUB 5,000 credited on January 10 and the schedule forecasts RUB 100 per bond on January 25 for 25 bonds
- **THEN** January shows RUB 5,000 received, RUB 2,500 expected, and RUB 7,500 combined even if the schedule includes January 10
- **AND** raising the current quantity to 26 increases only the forecast by RUB 100

#### Scenario: Missing history
- **WHEN** the period starts before the valuation date and actual receipts are unavailable
- **THEN** past scheduled payments are excluded, the known forecast is retained, and affected months and the overall flow are marked incomplete

#### Scenario: Closed position
- **WHEN** the period is entirely before valuation and complete history contains a redemption for a closed position
- **THEN** the actual redemption is counted once and the forecast is empty

### Requirement: Separate payment types
The result SHALL report coupons, interim principal repayments, and final redemptions separately. Monthly and period totals MUST sum known payments of all three types. Principal repayments are excluded from coupon income. The remaining principal SHALL be counted once as final redemption.

#### Scenario: Coupon and amortization on the same day
- **WHEN** four bonds pay RUB 34.41 in coupons and RUB 250 of principal per bond on the same day
- **THEN** coupons total RUB 137.64, amortization RUB 1,000, redemptions zero, and combined cash flow RUB 1,137.64
- **AND** both line items include date, issue, type, quantity, and total amount

#### Scenario: Final payment after amortization
- **WHEN** one bond pays the remaining RUB 250 and a RUB 8.60 coupon on its maturity date
- **THEN** the result includes RUB 250 of redemption, zero amortization, and RUB 258.60 combined without an extra payment of the original principal

### Requirement: Completeness of schedules and amounts
The library MUST distinguish unknown amounts, known zeros, and an absence of scheduled payments. For an unknown amount or uncovered interval, it SHALL retain known totals, identify the reason and the affected issue and date or interval, and mark affected months and the overall flow incomplete. Gaps outside the period have no effect.

#### Scenario: Unknown coupon beside a known coupon
- **WHEN** one issue pays a known RUB 500 in March and a second has a March coupon date with an unknown amount
- **THEN** the known total is RUB 500 and the second coupon retains its date and unknown amount

#### Scenario: Confirmed zero
- **WHEN** the schedule covers the entire period and its sole coupon explicitly pays zero kopecks
- **THEN** the zero-valued event is present, data is complete, and there is no unknown-amount warning

#### Scenario: Schedule ends before the period does
- **WHEN** January through March is requested, maturity is a year away, and schedule dates are confirmed only through February
- **THEN** March is incomplete with an issue and reason, while January and February remain complete if all amounts are known

### Requirement: Payment warning identity
Unknown-amount warnings SHALL identify the affected payment type. Missing-redemption warnings SHALL identify redemption. Schedule and history gap warnings SHALL leave the payment type unset. Ordered warnings MUST be independent of the order of input events and positions.

#### Scenario: Two unknown amounts on the same maturity date
- **WHEN** an issue with full schedule coverage has an unknown coupon and an unknown redemption on March 1, 2027, its maturity date
- **THEN** the two unknown-amount warnings identify coupon and redemption respectively
- **AND** reversing the input events produces the same ordered warnings and totals

#### Scenario: Unknown coupon beside a known redemption
- **WHEN** an issue has an unknown coupon and a known redemption of 25,000 kopecks on its maturity date
- **THEN** only the coupon has an unknown-amount warning and the redemption still contributes 25,000 kopecks

#### Scenario: Coverage gaps and missing redemption
- **WHEN** the forecast reaches maturity with a missing redemption event and coverage is unconfirmed for both schedule and history
- **THEN** the missing-redemption warning identifies redemption and both coverage gap warnings leave the payment type unset

### Requirement: Totals and monthly comparison
The library SHALL report totals by type, combined totals, separate actual and expected cash flows, and mean, minimum, and maximum monthly coupon amounts. Statistics SHALL include the known amounts for every month, including partial and empty ones. Ties use the earliest month. Incomplete data SHALL be flagged in the statistics.

#### Scenario: Mean and minimum exclude redemption
- **WHEN** three months have coupon payments of 100, 0, and 0 kopecks and the second has a redemption of 100,000 kopecks
- **THEN** the mean rounds to 33 kopecks, the minimum is the second month, and the maximum is the first
- **AND** coupons total 100 kopecks and combined cash flow totals 100,100 kopecks

#### Scenario: Empty portfolio
- **WHEN** there are no positions and the entire period falls within the forecast
- **THEN** every month has zero totals, the result is complete, and the minimum and maximum both select the first month

### Requirement: Input validation and monetary precision
Amounts SHALL be whole kopecks. The library MUST reject invalid dates, reversed periods, nonpositive quantities, missing or repeated position IDs, unsupported currencies, negative amounts, duplicate events, and inconsistent principal repayments. Overflow SHALL return an explicit error and a zero flow.

#### Scenario: Error source
- **WHEN** two events for an issue share a date and type, or a return on the maturity date is entered as both amortization and redemption
- **THEN** the error identifies the issue and date and no payment is counted twice

#### Scenario: Calculation overflow
- **WHEN** multiplying the per-bond amount by quantity or adding kopeck amounts would exceed signed 64-bit bounds
- **THEN** the library returns an overflow error and no calendar
