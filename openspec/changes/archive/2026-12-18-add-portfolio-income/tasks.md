# Tasks

## 1. Root types and immutable inputs

- [x] 1.1 Establish the root package and document civil dates, periods, strict parsing, money helpers and checked errors. Port existing date and money tests and verify leap years, upper bounds, half rounding and overflow with `go test .`.
- [x] 1.2 Implement and document coupon, repayment and issue validation plus catalog snapshots. Test missing versus malformed bounds, shifted payments, duplicate IDs and events, overlapping periods, nil versus zero, unsupported currencies and mutations through nested pointers.
- [x] 1.3 Implement and document portfolio construction, lookup, copied holdings and checked additions. Test empty and invalid inputs, quantity overflow and two independent purchases against the same unchanged baseline.
- [x] 1.4 Update contributor instructions and CI formatting checks to cover the module root, subpackages and internal helpers. Verify `gofmt -l .` produces no file names and CI no longer requires a directory named `bond`.

## 2. Shared calculation behavior

- [x] 2.1 Define and document parameters, granularity, intervals and series. Exercise all calendar partitions, default monthly behavior, invalid inputs, leap days, week and year transitions, clipped ends and year 9999 in table tests.
- [x] 2.2 Implement deterministic holding resolution, root warnings and scope propagation. Test missing held IDs, ignored extra issues, crossing gaps, typed warnings and stable ordering under input permutations.
- [x] 2.3 Implement totals-only traversal without allocating calendar rows. Add a long-range test or allocation check demonstrating that work does not grow per calendar day with fixed inputs.

## 3. Scheduled cash flow and breaking migration

- [x] 3.1 Replace the request and flow API with the three-argument calculation, ordered payment lines, typed totals and series accessors. Port payment tests for arbitrary dates, empty holdings, amortization, delayed settlement and overflow with a zero result.
- [x] 3.2 Implement payment coverage and local completeness. Verify missing principal leaves known coupons complete, nil differs from zero, missing coverage preserves known totals and a delayed supplied redemption prevents a false warning.
- [x] 3.3 Remove the old `bond` package, history types, valuation logic, source splits and embedded statistics. Migrate remaining cash-flow examples and tests, including both README snippets. Verify `go test ./cashflow` and inspect `go doc ./cashflow` for obsolete exports.
- [x] 3.4 Document the breaking migration in the changelog and both READMEs. Check that callers can locate the types, replacement errors, schedule mapping and the instructions for splitting credits and projections at the application cutoff.

## 4. Accrued coupon income

- [x] 4.1 Implement and document cumulative civil-day accrual and checked per-position arithmetic. Test 33/34/33 kopecks, per-bond half rounding, leap day, wide intermediates, final overflow and equality across adjacent subperiods.
- [x] 4.2 Implement income totals, series and ordered accrual details. Verify daily through yearly and totals-only reconciliation, shifted payment dates, the RUB 100 earned out of RUB 1,000 example and unchanged income when principal data changes.
- [x] 4.3 Implement accrual coverage independently of payment dates. Test leading, interior and trailing gaps, unknown amounts, known zero, omitted bounds, missing issues and maturity clipping. Document the need to load coupons paid beyond the request.

## 5. Statistics

- [x] 5.1 Implement and document summary fields and both clipping policies. Test equal-weight means, half rounding, earliest ties, zero counts, checked sums and the 50 versus 100 kopeck example.
- [x] 5.2 Handle empty and incomplete selections explicitly. Verify filtering before completeness checks, distinguish the two errors, exercise totals-only input and confirm the source series is unchanged.

## 6. Public example and integration checks

- [x] 6.1 Turn the fictional RUB 29,000 example in design.md into an external-package test using only public APIs. Assert baseline and both variants, monthly details, quarterly totals, averages and the opposite RUB 870 and RUB 261 differences.
- [x] 6.2 Repeat the comparison with B's April coupon omitted, unknown and restored. Verify the incomplete case retains RUB 1,000.40 of income, preserves RUB 1,270.40 of coupons and scopes the income warning to March.
- [x] 6.3 Publish the worked example in the English and Russian README sources and adapt the existing README consistency test. Verify both documents match the executable example and expected output, including checked errors and warning handling.
- [x] 6.4 Run `gofmt -l .`, `GOWORK=off go vet ./...`, `GOWORK=off go test -count=1 ./...` and `GOWORK=off go test -race -count=1 ./...`. Confirm clean formatting, passing checks, no new module dependencies and no v0.1 compatibility shims.
- [x] 6.5 Review the final exported surface against design.md and all six capability deltas. Verify deterministic results across input permutations and time zones, then run `openspec validate add-portfolio-income --strict`.
