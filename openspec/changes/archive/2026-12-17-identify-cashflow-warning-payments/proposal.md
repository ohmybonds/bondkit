# Proposal

## Why

An unknown coupon and an unknown redemption for the same issue on its maturity date produce indistinguishable warnings. Callers need to identify the affected payment without reconstructing the warning from the list of payments.

## What Changes

- Add the affected payment type to payment-specific warnings and define its zero value for coverage warnings.
- Make the order of typed warnings reproducible and preserve the existing cash-flow totals.
- Address release review findings in the README examples and public contribution instructions.

## Capabilities

### New Capabilities

### Modified Capabilities

- `bond-cashflow` identifies the payment associated with an unknown amount or missing redemption warning.

## Impact

`cashflow.Warning` gains an exported `PaymentType` field before the first release. Callers using keyed literals may omit it, and callers using unkeyed literals must update their literals. Coverage rules and monetary calculations retain their existing contract.
