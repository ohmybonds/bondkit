# Bond cash flow

## MODIFIED Requirements

### Requirement: Standalone calculation from positions
The library SHALL accept a fixed portfolio, catalog and calculation parameters. It SHALL calculate scheduled RUB payments for every held bond type by multiplying per-bond amounts by quantity, without a valuation date or receipt history. The result MUST be independent of network access, system time, machine time zone and input order.

#### Scenario: Mixed portfolio
- **WHEN** two fixed-rate government bonds pay 1,235 kopecks each and three corporate bonds pay 410 kopecks each in one month
- **THEN** monthly coupon payments total 3,700 kopecks with line items of 2,470 and 1,230 kopecks
- **AND** reordering the positions with no network access produces the same ordered result

#### Scenario: Scheduled payments throughout the request
- **WHEN** a caller supplies a past January schedule with payments on January 10 and January 25
- **THEN** both dates contribute using the supplied quantities with no history gap or received-versus-expected split

### Requirement: Calendar boundaries
The library SHALL include payments by payment date on both period bounds. It MUST use the shared calendar partition, preserve empty intervals in detailed output and distinguish calendar clipping from incomplete data. Accrual dates MUST NOT move a payment between intervals.

#### Scenario: Arbitrary period with an empty month
- **WHEN** the period is January 15 through March 10, 2028 and events occur on January 14 and 15 and March 10 and 11
- **THEN** only the January 15 and March 10 events are included
- **AND** with monthly detail January and March are partial, while February spans 29 days and has zero totals

#### Scenario: One day at year end
- **WHEN** both bounds are December 31, 2027
- **THEN** December contains only December 31 payments and January events are absent

#### Scenario: Twelve months including the current month
- **WHEN** a period of 12 calendar months including the anchor month is chosen on January 15, 2027
- **THEN** its bounds are January 1 and December 31, 2027 and payments before January 15 are included

### Requirement: Separate payment types
The result SHALL report known coupon, interim principal, final redemption and combined totals. Each type and all payments together MUST be available as separate series. Principal MUST stay out of coupon totals. Final principal SHALL be counted once. Detailed payment lines MUST carry date, issue, type, quantity and position amount, ordered by payment date, issue ID and type.

#### Scenario: Coupon and amortization on the same day
- **WHEN** four bonds pay RUB 34.41 in coupons and RUB 250 of principal per bond on the same day
- **THEN** coupons total RUB 137.64, amortization RUB 1,000, redemptions zero, and combined cash flow RUB 1,137.64
- **AND** both line items include date, issue, type, quantity, and total amount

#### Scenario: Final payment after amortization
- **WHEN** one bond pays the remaining RUB 250 and a RUB 8.60 coupon on its maturity date
- **THEN** the result includes RUB 250 of redemption, zero amortization, and RUB 258.60 combined without an extra payment of the original principal

#### Scenario: Delayed settlement
- **WHEN** an issue matures February 1 and its supplied redemption is paid on February 3
- **THEN** the redemption appears only on February 3 and the supplied event prevents a missing-redemption warning on February 1

### Requirement: Completeness of schedules and amounts
The library MUST distinguish unknown amounts, known zeros and confirmed absence of payments. It SHALL retain known totals and flag each affected series and interval for unknown amounts or unconfirmed dates. Check payment coverage from the request start through the earlier of the request end and the last of maturity and any supplied payment dates. Gaps outside this span MUST have no effect. Accrual coverage MUST NOT affect payment completeness.

#### Scenario: Unknown coupon beside a known coupon
- **WHEN** one issue pays a known RUB 500 in March and a second has a March coupon date with an unknown amount
- **THEN** the known total is RUB 500 and the second coupon retains its date and unknown amount

#### Scenario: Confirmed zero
- **WHEN** the schedule covers the entire period, maturity is later and the sole coupon explicitly pays zero kopecks
- **THEN** the zero-valued event is present, data is complete, and there is no unknown-amount warning

#### Scenario: Schedule ends before the period does
- **WHEN** January through March is requested, maturity is a year away, and schedule dates are confirmed only through February
- **THEN** March is incomplete with an issue and reason, while January and February remain complete if all amounts are known

#### Scenario: Unconfirmed dates with known payments
- **WHEN** an issue has no payment coverage and a scheduled RUB 100 coupon in the requested period before maturity
- **THEN** the RUB 100 remains in the total and all payment series are marked incomplete over the uncovered span

### Requirement: Payment warning identity
Unknown-amount warnings SHALL identify the affected payment type and date. Missing final redemption when maturity falls in the request MUST flag redemption on maturity. Schedule gaps and missing issues SHALL leave type unset. Typed warnings MUST affect only their type and combined payments. Ordered warnings MUST be independent of event and position order.

#### Scenario: Two unknown amounts on the same maturity date
- **WHEN** an issue with full schedule coverage has an unknown coupon and an unknown redemption on March 1, 2027, its maturity date
- **THEN** the two unknown-amount warnings identify coupon and redemption respectively
- **AND** reversing the input events produces the same ordered warnings and totals

#### Scenario: Unknown coupon beside a known redemption
- **WHEN** an issue has an unknown coupon and a known redemption of 25,000 kopecks on its maturity date
- **THEN** only the coupon has an unknown-amount warning and the redemption still contributes 25,000 kopecks

#### Scenario: Coverage gaps and missing redemption
- **WHEN** the request reaches maturity with a missing redemption event and unconfirmed payment coverage
- **THEN** the missing-redemption warning identifies redemption and the schedule gap leaves payment type unset

#### Scenario: Missing principal beside confirmed coupons
- **WHEN** payment coverage is confirmed through maturity, coupons are known and the final redemption is missing
- **THEN** the coupon series is complete while redemption and combined payments are incomplete

### Requirement: Input validation and monetary precision
Amounts SHALL be whole kopecks. The library MUST reject invalid dates, reversed periods, nonpositive quantities, missing IDs, duplicate catalog IDs, unsupported currencies, negative amounts, duplicate events and inconsistent principal repayments. A valid holding absent from the catalog SHALL instead produce a warning. Overflow SHALL return an explicit error and a zero result.

#### Scenario: Error source
- **WHEN** two events for an issue share a date and type, or a return on the maturity date is entered as both amortization and redemption
- **THEN** the error identifies the issue and date and no payment is counted twice

#### Scenario: Calculation overflow
- **WHEN** multiplying the per-bond amount by quantity or adding kopeck amounts would exceed signed 64-bit bounds
- **THEN** the library returns an overflow error and no calendar

## REMOVED Requirements

### Requirement: History and forecast
**Reason**: Credited receipts, closed positions and the cutoff between actual and projected amounts depend on account-specific information.
**Migration**: Split the period in the calling application, use actual receipts before its cutoff, then calculate scheduled payments from the cutoff onward. Merge the two parts in the caller.

### Requirement: Totals and monthly comparison
**Reason**: The separate payment types requirement now owns totals. Embedded monthly statistics and source splits do not apply across arbitrary series.
**Migration**: Read known amounts from the payment totals and pass the desired series to the statistics package. Handle incomplete intervals explicitly and maintain source splits in the application.
