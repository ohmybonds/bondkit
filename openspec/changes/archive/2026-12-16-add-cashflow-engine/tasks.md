# Tasks

## 1. Model and calendar

- [x] 1.1 Define kopeck-based `Money` and checked addition, multiplication, and average rounding. Test zero, half a kopeck, the int64 limit, and overflow.
- [x] 1.2 Add `Date`, inclusive `Period`, `CalendarMonths`, and `CalendarYear`. Test arbitrary periods, a single day, a year boundary, February 29, invalid dates, zero months, and reversed bounds. Document the 12-month period from January 15, 2027, in a Go example.
- [x] 1.3 Define bonds, positions, events, payment types, and coverage. Document amounts per bond and whole-bond quantities. Test unknown versus zero amounts, currency validation, duplicate events, and inconsistent principal repayment dates.

## 2. Forecast and history

- [x] 2.1 Expose `cashflow.Calculate(Request) (Flow, error)` and the public types. Test error classes, issue IDs, positive quantities, duplicates, and zero flow on errors.
- [x] 2.2 Build a month calendar and include the forecast from the valuation date. Test a mixed portfolio with 3,700 kopecks of coupons, an empty February, inclusive bounds, and position ordering.
- [x] 2.3 Include past receipts and document the day boundary. Test January with RUB 5,000 received and RUB 2,500 forecast, one additional bond, closed positions, overlapping sources, and missing history.
- [x] 2.4 Flag incomplete coverage and report warnings by interval and issue. Test an explicit zero, an unknown coupon, a date gap, an out-of-period unknown amount, missing final redemption, and months after maturity. Show the known subtotal in an example.

## 3. Totals and example

- [x] 3.1 Return totals by type and source with line items. Reconcile line items, months, and period totals. Test a coupon and amortization totaling RUB 1,137.64, a final redemption and coupon totaling RUB 258.60, and overflow.
- [x] 3.2 Add coupon-only statistics. Test ties, the 33-kopeck mean of 100/0/0, partial months, incomplete data, and an empty portfolio.
- [x] 3.3 Write a README and executable example with fictional positions, an arbitrary period, a calendar, and a warning. Document currency, units, supplied dates, and entitlement. Verify example output with `go test ./...`.

## 4. Acceptance

- [x] 4.1 Independently test the public API for position-order independence, no input mutation, and matching results under `TZ=UTC` and `TZ=Europe/Moscow`. Run `go test -count=1 ./...` under each.
- [x] 4.2 Run `GOPROXY=off CGO_ENABLED=0 go test -count=1 ./...` on Go 1.23 and run `go vet ./...`. Check that `go list -m all` lists only BondKit and examples use fictional data.
