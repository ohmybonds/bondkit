# Proposal

## Why

A coupon paid in January can include months of accrual before a purchase, while March earnings may arrive in April. BondKit v0.2.0 should let callers compare both outcomes for the same holdings and dates without supplying a transaction history.

## What Changes

- **BREAKING** Move shared types from `bond` to the module root. Separate immutable holdings from a reusable catalog of RUB issues, coupon periods and principal payments.
- **BREAKING** Replace `cashflow.Calculate(Request)` with a schedule-only calculation over a portfolio, catalog and period. Remove valuation dates, receipts, history coverage, source splits and embedded coupon statistics. Do not retain compatibility wrappers.
- Add `income.Calculate` for gross coupon income accrued under constant holdings. Use the actual days in each supplied coupon period and deterministic per-bond rounding.
- Give both calculations the same calendar boundaries, detail controls and warning model. Preserve known amounts when market data is incomplete. Keep payment and accrual completeness independent.
- Add `stats.Calculate` for either kind of series, with a choice of including clipped intervals or using full calendar intervals only.
- Publish migration guidance and a fictional RUB 29,000 comparison in both README languages as part of implementation.

## Capabilities

### New Capabilities

- `bond-model` defines civil dates, whole kopecks, validated issue schedules and catalog snapshots.
- `portfolio` defines immutable quantities by issue and hypothetical additions.
- `bond-income` calculates coupon accrual over intersecting coupon periods and identifies missing inputs.
- `time-series` defines shared detail levels, interval boundaries and completeness.
- `statistics` summarizes comparable intervals for a selected series.

### Modified Capabilities

- `bond-cashflow` projects scheduled payments by type and payment date for fixed holdings. It delegates interval construction and statistics to the shared capabilities and leaves actual receipts to the caller.

## Impact

The module path, Go 1.23 baseline and standard-library-only build stay unchanged. Callers must migrate imports, input construction, result handling and errors. Applications own actual credits, valuation cutoffs, ownership and settlement rules. Income inputs must include overlapping coupons even when paid after the requested period.

This change covers BondKit only. Pricing, purchase selection, yield, taxes, fees, trading gains, rate forecasts, average-month normalization and downstream application changes remain outside v0.2.0.
