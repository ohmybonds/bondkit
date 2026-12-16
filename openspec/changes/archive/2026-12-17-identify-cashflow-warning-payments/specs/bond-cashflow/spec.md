# Spec Delta

## ADDED Requirements

### Requirement: Payment warning identity
Unknown-amount warnings SHALL identify the affected payment type. Missing-redemption warnings SHALL identify redemption. Schedule and history gap warnings SHALL leave the payment type unset. Ordered warnings MUST be independent of the order of input events and positions.

#### Scenario: Two unknown amounts on the same maturity date
- **WHEN** an issue with full schedule coverage has an unknown coupon and an unknown redemption on March 1, 2027, its maturity date
- **THEN** the two unknown-amount warnings identify coupon and redemption respectively
- **AND** reversing the input events produces the same ordered warnings and totals

#### Scenario: Unknown coupon beside a known redemption
- **WHEN** an issue has an unknown coupon and a known redemption of 25,000 kopecks on its maturity date
- **THEN** only the coupon has an unknown-amount warning and the redemption still contributes 25,000 kopecks

#### Scenario: Coverage gaps and missing redemption
- **WHEN** the forecast reaches maturity with a missing redemption event and coverage is unconfirmed for both schedule and history
- **THEN** the missing-redemption warning identifies redemption and both coverage gap warnings leave the payment type unset
