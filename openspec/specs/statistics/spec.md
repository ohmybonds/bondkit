# statistics Specification

## Purpose

Summarize a single payment or accrual series with explicit treatment of clipped periods, known zeros and missing data.

## Requirements

### Requirement: Statistics for a selected series
Statistics SHALL operate on one series at its supplied granularity. The summary MUST return count, checked sum, arithmetic mean rounded to whole kopecks with ties up, minimum and maximum intervals including bounds and clipping flags, and zero count. Equal extrema MUST choose the earliest interval. All eligible intervals MUST have equal weight, including confirmed zeros. No monthly normalization SHALL be applied.

#### Scenario: Principal does not enter coupon statistics
- **WHEN** three months contain 100, 0 and 0 kopecks of coupons with a separate 100000 kopeck redemption in month two
- **THEN** the coupon summary has count 3, total 100, mean 33, zero count 2, minimum in month two and maximum in month one
- **AND** the total payments series sums to 100100 kopecks

#### Scenario: Equal extrema
- **WHEN** all three accrual intervals are complete zeros
- **THEN** both extrema identify the first interval, the mean is zero and the zero count is three

### Requirement: Calendar clipping policy
Statistics SHALL include clipped intervals by default. Full-periods-only mode MUST discard clipped intervals before checking data completeness or computing any statistic. Both modes MUST leave the input unchanged.

#### Scenario: Different denominators
- **WHEN** amounts are 10, 100 and 40 kopecks for January 15 through 31, all of February and March 1 through 10
- **THEN** the default count is three, total is 150 and mean is 50 kopecks
- **AND** full-periods-only selects February alone with count one, total and mean of 100 kopecks

### Requirement: Unavailable summaries
A request with no eligible intervals SHALL return a distinct no-intervals error. Any incomplete eligible interval MUST cause an incomplete-series error. A sum outside the money range MUST produce an overflow error. Each failure SHALL return a zero summary without treating unknown amounts as observations.

#### Scenario: Incomplete interval excluded by policy
- **WHEN** a clipped January is incomplete and a full February is complete with 75 kopecks
- **THEN** the default summary fails with an incomplete-series error
- **AND** full-periods-only succeeds with February alone

#### Scenario: No observations
- **WHEN** a caller supplies a totals-only series or excludes every interval as clipped
- **THEN** statistics return a no-intervals error instead of a zero-valued observation
