# Proposal

## Why

Investors need to distinguish coupon income from repayment of principal, particularly when both arrive on the same day. BondKit v0.1.0 provides a reproducible calendar for applications that analyze bond portfolios.

## What Changes

- Define a public Go model for RUB bond positions, civil dates, periods, and payments.
- Calculate cash flows from supplied schedules over an arbitrary period with an explicit valuation date. Separate actual receipts from forecast payments.
- Report coupons, interim principal repayments, and final redemptions separately, with line items and monthly totals.
- Preserve known amounts when schedules are incomplete and distinguish unknown amounts from confirmed zeros.
- Provide a self-contained example and hand-checkable test cases using fictional holdings.

## Capabilities

### New Capabilities

- `bond-cashflow` provides a portfolio cash-flow calendar from positions, scheduled events, and available history.

### Modified Capabilities

## Impact

The `bond` and `cashflow` packages use the Go standard library. The caller supplies payment data and determines entitlement. Portfolio comparison, purchase selection, taxes, accrued interest, reinvestment, external integrations, and publishing are outside this change.
