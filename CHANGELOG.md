# Changelog

## v0.1.0

- Add `bond` types for RUB bond issues, positions, scheduled payments, inclusive civil-date periods, and checked kopeck arithmetic.
- Add `cashflow.Calculate` for monthly portfolios with actual receipts, forecasts, coupon statistics, and separate totals for coupons, amortization, and final redemption.
- Preserve known amounts alongside explicit warnings for incomplete schedules, unknown amounts, missing redemption, and incomplete receipt history.
- Identify the payment type in unknown-amount and missing-redemption warnings.
- Support Go 1.23 or later using only the standard library.
