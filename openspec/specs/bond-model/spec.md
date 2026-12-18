# bond-model Specification

## Purpose

Represent a reusable snapshot of RUB issues and preserve the distinction between payment dates, earning periods and missing market data.

## Requirements

### Requirement: Civil dates and exact amounts
The library SHALL use Gregorian dates in years 1 through 9999, inclusive request bounds and signed 64-bit whole kopecks. It MUST reject invalid dates, reversed ranges and negative scheduled amounts. Checked arithmetic MUST report overflow without wrapping. An absent amount SHALL mean unknown and an explicit zero SHALL mean known zero.

#### Scenario: Twelve calendar months from an anchor
- **WHEN** the caller requests 12 calendar months starting with the month containing January 15, 2027
- **THEN** the period runs from January 1 through December 31, 2027, identical to calendar year 2027
- **AND** zero months, a range extending into year 10000 and February 29, 2027 are invalid

#### Scenario: Three distinct coupon states
- **WHEN** one amount is absent, another is zero and a third is 50 kopecks
- **THEN** the catalog preserves all three states and rejects a negative amount

### Requirement: Catalog snapshots
A catalog SHALL store at most one issue per nonblank, opaque ID. Each issue MUST have currency RUB and a valid maturity. Supplied payment coverage MUST be a valid inclusive range. Absent coverage means unconfirmed payment dates. Construction and lookup SHALL isolate all mutable input and output data from the catalog.

#### Scenario: Reusing a schedule
- **WHEN** a caller changes input slices, coverage or pointed-to amounts after construction and then mutates a retrieved issue
- **THEN** a fresh lookup still returns the original schedule and coverage
- **AND** an absent ID returns a failed lookup without inventing an issue

#### Scenario: Invalid catalog
- **WHEN** two entries share an ID, an ID is blank, a currency is unsupported or coverage is reversed
- **THEN** construction fails with field and issue context where available

### Requirement: Coupon and principal schedules
A coupon SHALL carry a payment date and either both accrual bounds or neither. Supplied periods MUST have positive length, exclude their end, end by maturity and never overlap for one issue. Repayments MUST distinguish interim amortization before maturity from a single final redemption at or after maturity. Payment dates MUST be valid. Duplicate payments of one type on one date for one issue MUST fail validation.

#### Scenario: Payment date differs from accrual end
- **WHEN** a coupon accrues from January 1 up to February 1 and both coupon and final principal are paid February 3 after February 1 maturity
- **THEN** the catalog preserves both dates and both payment types

#### Scenario: Missing information remains usable
- **WHEN** a coupon has a valid payment date but both accrual bounds are absent
- **THEN** the coupon remains available for payment calculations and provides no accrual coverage

#### Scenario: Contradictory inputs
- **WHEN** one accrual bound is missing, two periods overlap, a coupon is duplicated, two final redemptions exist or amortization occurs at maturity
- **THEN** validation fails with the issue and offending field and date where available
- **AND** adjacent periods sharing only an exclusive end and inclusive start are valid
