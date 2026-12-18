# Design

## Context

In v0.1.0, `bond.Position` embeds an issue, a scheduled event carries only a payment date, and `cashflow.Calculate` combines receipts and forecasts at a valuation date. This couples a reusable schedule to a single holding and loses the boundaries needed to allocate income. See [the proposal](proposal.md) for the intended change.

## Goals / Non-Goals

- Build the catalog once, apply alternative additions independently and run either calculation over identical dates.
- Make the known amount, the affected issue and the reason for any missing contribution observable without reconstructing a calendar.
- Keep provider-specific ingestion, entitlement, transactions and scenario ranking outside the library. Gross coupon accrual measures one component of earnings. It excludes price changes and gains or losses on principal.

## Decisions

### One root package and three independent consumers

The module root owns shared values. `cashflow`, `income` and `stats` each import `github.com/ohmybonds/bondkit`. The root imports none of them. Separate packages for each value family would increase imports and require names like `portfolio.Portfolio`. A combined analysis facade would couple the two calculations and their costs. Keep one explicit call per calculation.

The following is the proposed public surface. Signatures use package-local names in the root. Existing civil-date and money operations move with their checked semantics.

```go
type Money int64
func Amount(kopecks Money) *Money
func NewDate(year int, month time.Month, day int) (Date, error)
func ParseDate(s string) (Date, error)
func MustDate(s string) Date
type Period struct { From, To Date }
func CalendarMonths(anchor Date, n int) (Period, error)
func CalendarYear(year int) (Period, error)

type PaymentType string // PaymentCoupon, PaymentAmortization, PaymentRedemption
type Coupon struct {
    AccrualStart, AccrualEnd Date
    PaymentDate Date
    Amount *Money
}
type Repayment struct {
    PaymentDate Date
    Type PaymentType
    Amount *Money
}
type Bond struct {
    ID, Currency string
    Maturity Date
    Coupons []Coupon
    Repayments []Repayment
    PaymentCoverage *Period
}

func NewCatalog(issues []Bond) (Catalog, error)
func (c Catalog) Get(id string) (Bond, bool)
func (c Catalog) Contains(id string) bool
func (c Catalog) Len() int

func NewPortfolio(holdings map[string]int64) (Portfolio, error)
func (p Portfolio) Holdings() map[string]int64
func (p Portfolio) Quantity(id string) int64
func (p Portfolio) Contains(id string) bool
func (p Portfolio) Len() int
func (p Portfolio) WithAdded(other Portfolio) (Portfolio, error)
```

Use strict YYYY-MM-DD parsing. Reserve the panic-on-invalid helper for constants in examples and tests. Retain `Date.Valid/Year/Month/Compare/AddDays/String`, `Period.Valid/Contains`, `Money.Add/Mul/Average`, payment type validation and issue validation. Prefix payment constants to avoid the `Coupon` type collision. Preserve wire values `coupon`, `amortization`, `redemption`. Only the latter two are valid repayment kinds.

Use private storage with defensive copies through slices, maps and pointed-to amounts and periods. Sort before validation and traversal for reproducible failures and output. Empty snapshots behave as empty inputs. Reuse a catalog across scenarios. The initial API needs no mutation, subtraction, trade ledger or catalog embedded in a portfolio.

### Shared output vocabulary

```go
type Granularity uint8 // Monthly (zero), Daily, Weekly, Quarterly, Yearly, TotalOnly
type Params struct {
    Period Period
    Granularity Granularity
}
type Interval struct {
    Period Period
    Amount Money
    PartialPeriod, Complete bool
}
type Series struct {
    Period Period
    Granularity Granularity
    Intervals []Interval
    Complete bool
}
type WarningCode string
type Warning struct {
    Code WarningCode
    BondID string
    Period Period
    PaymentType PaymentType
}
```

Use one internal calendar partitioner for both engines. Keep implementation helpers below `internal/` where useful. Compute boundaries with Gregorian day indices, avoiding elapsed hours and duration limits. Emit every intersecting bucket. In `TotalOnly`, accumulate per issue directly over the request and omit detail rows. Preserve the requested range, completeness and warnings even when series have no intervals.

| Package | Contract |
| --- | --- |
| `cashflow` | `Calculate(bondkit.Portfolio, bondkit.Catalog, bondkit.Params) (Result, error)`. Result exposes `Period`, `Granularity`, `Totals`, `Payments []Payment`, `Complete`, `Warnings []bondkit.Warning`. |
| `cashflow` | `Totals` has `Coupons`, `Amortization`, `Redemptions`, `Total` in kopecks. Each payment has `BondID`, `Date`, `Type`, `Quantity`, `Amount *bondkit.Money` for the position. Methods `Coupons()`, `Amortizations()`, `Redemptions()`, `TotalPayments()` each return a `bondkit.Series`. |
| `income` | Same arguments and return pattern. Result exposes `Period`, `Granularity`, `Total`, `Accruals []Accrual`, `Complete`, `Warnings []bondkit.Warning` and `Series() bondkit.Series`. Each accrual carries `BondID`, inclusive `Period`, `Quantity`, and nullable `AmountPerBond` and `Amount` in kopecks. |
| `stats` | `Calculate(bondkit.Series, ...Option) (Summary, error)` and `FullPeriodsOnly() Option`. Summary has integer `Count`, `ZeroCount`, monetary `Total`, `Average`, and `Min`, `Max` as intervals. |

Filter clipped periods first when requested. A statistic over unknown contributions can incorrectly identify the weakest month. Return `stats.ErrIncompleteSeries` if a selected interval is incomplete and `stats.ErrNoIntervals` for an empty selection. A successful summary is complete by construction. The original series and its known amounts remain available. Never infer completeness from a nonzero amount.

### Independent coverage and diagnostics

The caller supplies the union of payments dated in the request and coupons whose earning periods overlap it. Include a delayed final repayment when maturity falls in the request, even if settlement lies outside it. Never derive the accrual end from a shifted payment date without a source guarantee.

| Input condition | Scheduled payments | Coupon income |
| --- | --- | --- |
| Missing held ID | `missing_issue` across the request | Same |
| Unconfirmed payment dates | `schedule_gap` for uncovered active dates across all types | Use accrual bounds independently |
| No final repayment supplied at requested maturity | `missing_redemption` for redemption | No effect |
| Known payment with both accrual dates absent | Include on payment date | `accrual_gap` for days left uncovered |
| Unknown coupon amount | `unknown_amount` on payment date if included | `unknown_amount` over the intersecting earning days |
| Unknown principal amount | `unknown_amount` for that type and payment date | No effect |

Use corresponding exported warning codes `MissingIssue`, `ScheduleGap`, `MissingRedemption`, `AccrualGap`, `UnknownAmount`. A nil amount preserves an unknown line. A gap has no fabricated line. Accumulate all known contributions, then propagate warning scopes to intervals, series and overall results. Derive warnings from source spans before bucketing to keep them independent of granularity.

Payment coverage confirms dates only. Check it through maturity or a later supplied payment, clipped to the request. For accrual, subtract the union of supplied periods from requested days before maturity. A missing leading period is unconfirmed because the model has no issue date. Explicit zero coupons can establish confirmed zero accrual. Missing both bounds allows payment-only inputs. A single bound, overlap or contradictory schedule is invalid.

Use `errors.Is` with root `ErrInvalidInput` and `ErrOverflow` and `errors.As` with `*bondkit.ValidationError` carrying field, issue, date and problem where available. Discard partial results on errors. Warnings alone leave the calculation error nil.

### Allocate cumulative kopecks

For a coupon of C kopecks over [s, e), let D be the number of civil days from s to e. For any day boundary t calculate the cumulative amount per bond.

```text
elapsed(t) = clamp(ordinal(t) - ordinal(s), 0, D)
F(t)       = round_half_up(C * elapsed(t) / D)
earned     = quantity * (F(after last included day) - F(first included day))
```

Use integer boundary indices so an inclusive upper bound of 9999-12-31 needs no out-of-range Date. Divide C into quotient and remainder by D before multiplying, or use exact wide intermediates. Check position products and sums. Rounding each day's fraction separately would lose one kopeck for 100 kopecks over three days. Cumulative rounding gives 33, 34, 33. Shared boundaries cancel across adjacent intervals. This model measures gross coupon accrual under fixed holdings, without claiming to reproduce every exchange's settlement conventions.

### Worked example for a RUB 29,000 purchase

All issues are fictional. Compare January 1 through March 31, 2027, inclusive. Assume each additional bond costs RUB 1,000 including accrued interest, with no fees. The caller has already converted the budget to 29 bonds. Holdings are constant in each scenario and the caller has confirmed entitlement. The helper below specifies the complete input for a future executable example.

```go
d := bondkit.MustDate
q1 := bondkit.Period{From: d("2027-01-01"), To: d("2027-03-31")}
params := bondkit.Params{Period: q1, Granularity: bondkit.Monthly}
coupon := func(start, end string, amount bondkit.Money) bondkit.Coupon {
    return bondkit.Coupon{
        AccrualStart: d(start), AccrualEnd: d(end),
        PaymentDate: d(end), Amount: bondkit.Amount(amount),
    }
}
issue := func(id, maturity string, principal bondkit.Money, coupons ...bondkit.Coupon) bondkit.Bond {
    return bondkit.Bond{
        ID: id, Currency: "RUB", Maturity: d(maturity),
        PaymentCoverage: &q1, Coupons: coupons,
        Repayments: []bondkit.Repayment{{
            PaymentDate: d(maturity), Type: bondkit.PaymentRedemption,
            Amount: bondkit.Amount(principal),
        }},
    }
}
catalog, err := bondkit.NewCatalog([]bondkit.Bond{
    issue("A", "2027-07-14", 100000,
        coupon("2026-07-19", "2027-01-15", 5400),
        coupon("2027-01-15", "2027-07-14", 5400)),
    issue("B", "2027-04-01", 100000,
        coupon("2027-01-01", "2027-02-01", 1200),
        coupon("2027-02-01", "2027-03-01", 1200),
        coupon("2027-03-01", "2027-04-01", 1200)),
    issue("C", "2027-02-01", 25000,
        coupon("2027-01-01", "2027-02-01", 860)),
})
if err != nil { return err }
base, err := bondkit.NewPortfolio(map[string]int64{"A": 10, "C": 4})
if err != nil { return err }
for _, id := range []string{"A", "B"} {
    buy, err := bondkit.NewPortfolio(map[string]int64{id: 29})
    if err != nil { return err }
    candidate, err := base.WithAdded(buy)
    if err != nil { return err }
    flow, err := cashflow.Calculate(candidate, catalog, params)
    if err != nil { return err }
    earned, err := income.Calculate(candidate, catalog, params)
    if err != nil { return err }
    fmt.Println(id, flow.Totals, earned.Total, flow.Warnings, earned.Warnings)
    if !flow.Coupons().Complete || !earned.Complete { continue }
    paidStats, err := stats.Calculate(flow.Coupons())
    if err != nil { return err }
    earnedStats, err := stats.Calculate(earned.Series(), stats.FullPeriodsOnly())
    if err != nil { return err }
    fmt.Println(paidStats.Average, earnedStats.Average)
}
```

The fragment assumes a function returning an error. Tables show RUB. The API uses kopecks.

| Holdings | Jan / Feb / Mar coupons | Jan / Feb / Mar accrued | Coupons | Principal | Total cash | Accrued |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| 10 A, 4 C | 540 / 34.40 / 0 | 127.40 / 84 / 93 | 574.40 | 1,000 | 1,574.40 | 304.40 |
| Add 29 A | 2,106 / 34.40 / 0 | 397.10 / 327.60 / 362.70 | 2,140.40 | 1,000 | 3,140.40 | 1,087.40 |
| Add 29 B | 540 / 382.40 / 348 | 475.40 / 432 / 441 | 1,270.40 | 1,000 | 2,270.40 | 1,348.40 |

Each A earns RUB 54 over 180 days, or RUB 27 over Q1's 90 days. Each B earns RUB 36, with only RUB 24 paid by March 31. The additions earn RUB 783 and RUB 1,044 respectively. A pays RUB 870 more in coupons while B earns RUB 261 more. C's remaining principal contributes exactly once. The rounded monthly coupon and income averages in kopecks are 71347 and 36247 for A, 42347 and 44947 for B.

Remove B's coupon paid April 1 but keep confirmed Q1 payment coverage. Candidate B still has complete Q1 coupon payments of RUB 1,270.40. March income retains RUB 93 from A, known quarterly income drops to RUB 1,000.40 and an accrual gap covers March. Both January and February remain complete. Restoring the dates with a nil amount changes the warning to unknown amount. Restoring the amount closes the gap.

## Risks / Trade-offs

- Payment-only feeds can produce plausible yet incomplete income. Show warnings alongside known totals and test the missing-April case.
- Incorrect entitlement masking can erase valid accrual inputs. Preserve contractual amounts and apply account-specific eligibility in the caller's payment view.
- Defensive copies cost memory. Reuse catalog snapshots, visit held IDs only and skip details for totals-only comparisons.
- Calendar expansion can be expensive over long ranges. Generate only requested buckets and avoid daily iteration for coarse results.

## Migration Plan

1. Replace imports of `bond` with the module root, aggregate quantities by ID and construct an independent catalog. Map event amounts to coupon or repayment amounts and rename `Coverage` to `PaymentCoverage`. Supply verified accrual bounds when available.
2. Replace `cashflow.Request` and `Flow` with the three-argument calculation and `Result`. Move the cutoff, actual credits including closed holdings, history gaps and source splits to the application. For an existing mixed calendar, project only dates from the cutoff onward and merge with earlier credits exactly once.
3. Replace embedded statistics with explicit series calls. Handle incomplete data and root errors. Load overlapping accrual periods separately from payment-date filtering. Keep actual account results separate from a constant-holdings scenario.
4. Update examples, CI paths, contributor checks and both READMEs together. Document the breaking migration in the changelog. Keep v0.1.0 available to consumers until they migrate. Roll back by restoring their previous adapter and module pin together. This plan performs no publishing or downstream edits.
