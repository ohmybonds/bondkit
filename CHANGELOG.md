# Changelog

## v0.2.0

- **Breaking:** Replace the `bond` package with shared types in the module root, including immutable `Portfolio` and `Catalog` snapshots. Split scheduled events into coupons and repayments, and rename coverage to `PaymentCoverage`.
- **Breaking:** Use `cashflow.Calculate(portfolio, catalog, params)` for scheduled payments. Apply the cutoff and merge earlier credits in the calling application. Use `bondkit.ErrInvalidInput` and `bondkit.ErrOverflow` for calculation errors.
- Add gross coupon accrual, shared calendar series, and statistics over a selected series. Track completeness separately for scheduled payments and accrual.

## v0.1.0

- Add `bond` types for RUB bond issues, positions, scheduled payments, inclusive civil-date periods, and checked kopeck arithmetic.
- Add `cashflow.Calculate` for monthly portfolios with actual receipts, forecasts, coupon statistics, and separate totals for coupons, amortization, and final redemption.
- Preserve known amounts alongside explicit warnings for incomplete schedules, unknown amounts, missing redemption, and incomplete receipt history.
- Identify the payment type in unknown-amount and missing-redemption warnings.
- Support Go 1.23 or later using only the standard library.
