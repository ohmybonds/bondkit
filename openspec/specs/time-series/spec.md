# time-series Specification

## Purpose

Give scheduled payments and coupon accruals identical calendar boundaries so callers can compare series for any inclusive date range.

## Requirements

### Requirement: Common calendar partitions
Both calculations SHALL accept an inclusive period and the same detail levels. Monthly SHALL be the default. Daily, Monday through Sunday weekly, calendar monthly, calendar quarterly and calendar yearly detail MUST include all intersecting intervals in chronological order, clipped to the request with no gaps or overlaps. Empty intervals MUST remain present. Invalid periods and unknown detail levels MUST return an error and a zero result.

#### Scenario: Clipped but complete
- **WHEN** a caller requests January 15 through March 10, 2028 with complete data and default detail
- **THEN** both calculations return January 15 through 31, February 1 through 29 and March 1 through 10
- **AND** only January and March are partial calendar periods and every interval is complete

#### Scenario: Calendar alignment
- **WHEN** the request covers Sunday December 31, 2028 through Monday January 1, 2029
- **THEN** daily detail gives two full days and weekly, quarterly and yearly detail each give two clipped intervals

#### Scenario: End of supported range
- **WHEN** the request ends on December 31, 9999
- **THEN** interval construction includes the final day without requiring a valid date in year 10000

### Requirement: Totals without detail
The totals-only mode SHALL preserve known totals, completeness and ordered warnings from detailed calculation without emitting intervals, payment lines or accrual lines. It MUST avoid building a calendar proportional to the number of requested days.

#### Scenario: Comparing detail levels
- **WHEN** a caller calculates the same inputs with daily, monthly and totals-only detail
- **THEN** each calculation has identical period amounts and warnings at every level
- **AND** only totals-only omits all interval and event detail

### Requirement: Local completeness
Each series SHALL expose its requested period, detail level, completeness and ordered intervals. Each interval MUST carry its inclusive bounds, known amount, calendar clipping flag and data completeness. Warnings MUST affect only intersecting intervals and relevant series. A complete empty interval SHALL have zero amount. An incomplete interval with no known contributions MUST remain distinguishable from a confirmed zero.

#### Scenario: Incomplete December
- **WHEN** all amounts are known except a December coupon in an otherwise confirmed calendar year
- **THEN** the coupon series is incomplete and only December is incomplete within it
- **AND** an unaffected principal series remains complete

#### Scenario: Empty portfolio
- **WHEN** a valid three-month period is calculated with no holdings
- **THEN** each monthly series has three complete zero intervals and the results have no warnings

### Requirement: Deterministic output and failures
Both calculations MUST be independent of clock, time zone, network access and input ordering. Warnings SHALL be ordered by start date, issue ID, code, payment type and end date. A coverage gap SHALL describe a maximal contiguous affected span within the request independently of detail. Invalid input or arithmetic overflow MUST produce an error and a zero result. Missing data alone MUST preserve known amounts without a calculation error.

#### Scenario: Gap crosses intervals
- **WHEN** a single missing span covers January 30 through February 2
- **THEN** one warning identifies all four days in either daily or monthly output
- **AND** only intervals intersecting that span are affected
