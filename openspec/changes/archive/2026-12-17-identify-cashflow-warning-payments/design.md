# Design

## Context

The forecast already stores the payment type on each line item. Warnings describing an unknown amount can copy the type directly. A missing redemption describes an expected type even when there is no corresponding payment. A coverage gap describes an interval rather than a specific payment.

## Goals / Non-Goals

- Disambiguate warnings that share an issue, date, and code.
- Preserve coverage decisions, prior sort keys, and monetary totals.
- Verify compatibility with a consumer that derives payment kinds from line items. Consumer changes and publication are outside the scope.

## Decisions

- Add `Warning.PaymentType` using `bond.PaymentType`. Leave its empty value for history and schedule gaps.
- Use payment type after warning code to break ordering ties. Derive the type before sorting.
- Normalize CRLF on reads in the README comparison test. Keep exact code and expected-output comparisons after normalization.

## Risks / Trade-offs

- The warning struct changes shape before the first public version. Keyed literals remain source-compatible, while unkeyed literals require an additional value.
- Coverage warnings have no payment type and should continue to be handled as interval-level diagnostics.
