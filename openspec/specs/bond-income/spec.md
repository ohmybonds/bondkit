# bond-income Specification

## Purpose

Measure gross coupon income attributable to days held in a requested period, independently of when the investor receives cash.

## Requirements

### Requirement: Accrual under fixed holdings
The income calculation SHALL use the same portfolio, catalog and parameters as cash flow. It MUST include every intersecting coupon period regardless of payment date and use the quantity held throughout the request. Principal, quoted prices, discount, premiums, taxes, fees, trading gains and reinvestment MUST have no effect. It SHALL use supplied coupon amounts after amortization without scaling them again.

#### Scenario: A coupon is mostly earned before the request
- **WHEN** a single bond pays RUB 1,000 for 100 days and the request covers the final 10 accrual days plus the payment day at maturity
- **THEN** accrued income is RUB 100 while the coupon payment is RUB 1,000
- **AND** redemption adds no income

#### Scenario: Principal is returned mid-period
- **WHEN** two bonds each amortize RUB 250 between two fully included coupons worth RUB 40 and RUB 30 per bond
- **THEN** income is RUB 140 even if the amortization amount is unavailable

### Requirement: Additive daily allocation
For each coupon the calculation SHALL round cumulative accrued kopecks per bond at each boundary to the nearest integer, halves up. The fraction is elapsed civil days clamped to the coupon length divided by its actual day count. It MUST subtract the rounded value at the first included day's start from the rounded value just after the last included day, then multiply by quantity. Arithmetic MUST preserve exact results whenever representable.

#### Scenario: A rounding remainder across three days
- **WHEN** two bonds each accrue 100 kopecks over three days
- **THEN** per-bond cumulative values are 0, 33, 67 and 100 kopecks
- **AND** daily totals are 66, 68 and 66 kopecks, summing to the same 200 as a single calculation

#### Scenario: Half a kopeck per bond
- **WHEN** three bonds each earn one kopeck over two days
- **THEN** the first day earns three kopecks and the second earns zero

#### Scenario: Leap day and exclusive end
- **WHEN** a coupon worth 300 kopecks runs from February 28 up to March 2, 2028
- **THEN** February 29 and March 1 earn 100 kopecks each and March 2 earns nothing from that coupon

#### Scenario: Large intermediate product
- **WHEN** one bond earns 9223372036854775807 kopecks over three days
- **THEN** the full period returns that amount even though multiplying by three first would overflow
- **AND** the full period for two such bonds fails with an overflow error and a zero result

### Requirement: Accrual coverage and known subtotals
Income SHALL check requested days strictly before maturity against the union of supplied accrual periods, independently of payment coverage. Uncovered spans MUST yield accrual-gap warnings. Covered days with unknown amounts MUST yield unknown-amount warnings instead. Each warning MUST identify the issue, coupon type and affected inclusive dates. Known subtotals SHALL remain available. No income or gap SHALL arise on or after maturity.

#### Scenario: Coupon paid outside the window
- **WHEN** 29 bonds each earn RUB 12 in each month of Q1 2027, payable on the first day of the following month, with maturity on April 1
- **THEN** Q1 income is RUB 1,044 and Q1 coupon payments are RUB 696
- **AND** omitting the period paid April 1 leaves RUB 696 of known income and a March 1 through 31 accrual gap
- **AND** confirmed Q1 payment completeness is unchanged

#### Scenario: Amount missing, zero or unknown payment coverage
- **WHEN** January has a known zero coupon, February has a dated coupon of unknown amount and payment coverage is absent
- **THEN** January income is complete at zero and February income is incomplete with an unknown-amount warning only
- **AND** the missing payment coverage does not cause an income warning

#### Scenario: Missing bounds
- **WHEN** a coupon has a known payment and no accrual bounds and no other period covers the requested days before maturity
- **THEN** those days have an accrual gap and the payment remains usable in cash flow

### Requirement: Traceable accrual details
With interval detail enabled the result SHALL expose each coupon's contribution per intersecting interval, including issue ID, inclusive overlap, quantity, per-bond accrual and position accrual. Unknown amounts MUST remain absent on both amount fields. Overlaps MUST be ordered by start, issue ID and end. The known detail sums MUST reconcile with interval and period income.

#### Scenario: One coupon crosses a month boundary
- **WHEN** two bonds each earn 300 kopecks from January 31 up to February 3 with monthly detail
- **THEN** the January 31 contribution is 200 kopecks and the February 1 through 2 contribution is 400 kopecks
- **AND** the period earns 600 kopecks
