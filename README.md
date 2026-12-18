# BondKit

BondKit calculates scheduled cash flows and gross coupon income for RUB bond portfolios. Both calculations use the same fixed holdings and caller-supplied catalog.

[Русский](README.ru.md)

## Install

Go 1.23 or later. Run this in your Go module.

```sh
go get github.com/ohmybonds/bondkit@v0.2.0
```

[Root API](https://pkg.go.dev/github.com/ohmybonds/bondkit) · [Cash flow](https://pkg.go.dev/github.com/ohmybonds/bondkit/cashflow) · [Income](https://pkg.go.dev/github.com/ohmybonds/bondkit/income) · [Statistics](https://pkg.go.dev/github.com/ohmybonds/bondkit/stats) · [OpenSpec](openspec)

## Quick start

Scheduled cash flow places each payment on its payment date. Accrued coupon income allocates the same coupon across its earning days. On January 31, the bond earns 100 kopecks, and its coupon is paid on February 1.

```go
package main

import (
	"fmt"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
)

func main() {
	day := kit.MustDate("2028-01-31")
	p := kit.Period{From: day, To: day}
	payday := kit.MustDate("2028-02-01")
	portfolio, err := kit.NewPortfolio(map[string]int64{"DEMO": 1})
	if err != nil {
		panic(err)
	}
	catalog, err := kit.NewCatalog([]kit.Bond{{
		ID: "DEMO", Currency: "RUB", Maturity: payday, PaymentCoverage: &p,
		Coupons: []kit.Coupon{{
			AccrualStart: kit.MustDate("2028-01-01"), AccrualEnd: payday,
			PaymentDate: payday, Amount: kit.Amount(3100),
		}},
	}})
	if err != nil {
		panic(err)
	}
	params := kit.Params{Period: p}
	paid, err := cashflow.Calculate(portfolio, catalog, params)
	if err != nil {
		panic(err)
	}
	earned, err := income.Calculate(portfolio, catalog, params)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Coupon payments: %d kopecks\n", paid.Totals.Coupons)
	fmt.Printf("Accrued coupon income: %d kopecks\n", earned.Total)
}
```

```text
Coupon payments: 0 kopecks
Accrued coupon income: 100 kopecks
```

<details>
<summary>Worked comparison for a RUB 29,000 purchase</summary>

Compare the same baseline with two fictional purchases in the first quarter of 2027. A RUB 29,000 budget buys 29 bonds at RUB 1,000 each. The example prints all amounts in kopecks.

```go
package main

import (
	"fmt"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
	"github.com/ohmybonds/bondkit/stats"
)

func comparisonInputs(includeApril bool, aprilAmount *kit.Money) (kit.Portfolio, kit.Catalog, kit.Params, error) {
	d := kit.MustDate
	q1 := kit.Period{From: d("2027-01-01"), To: d("2027-03-31")}
	params := kit.Params{Period: q1}
	coupon := func(start, end string, amount kit.Money) kit.Coupon {
		return kit.Coupon{AccrualStart: d(start), AccrualEnd: d(end), PaymentDate: d(end), Amount: kit.Amount(amount)}
	}
	issue := func(id, maturity string, principal kit.Money, coupons ...kit.Coupon) kit.Bond {
		return kit.Bond{ID: id, Currency: "RUB", Maturity: d(maturity), PaymentCoverage: &q1, Coupons: coupons,
			Repayments: []kit.Repayment{{PaymentDate: d(maturity), Type: kit.PaymentRedemption, Amount: kit.Amount(principal)}}}
	}
	b := issue("B", "2027-04-01", 100000,
		coupon("2027-01-01", "2027-02-01", 1200),
		coupon("2027-02-01", "2027-03-01", 1200))
	if includeApril {
		b.Coupons = append(b.Coupons, kit.Coupon{
			AccrualStart: d("2027-03-01"), AccrualEnd: d("2027-04-01"), PaymentDate: d("2027-04-01"), Amount: aprilAmount,
		})
	}
	catalog, err := kit.NewCatalog([]kit.Bond{
		issue("A", "2027-07-14", 100000,
			coupon("2026-07-19", "2027-01-15", 5400),
			coupon("2027-01-15", "2027-07-14", 5400)),
		b,
		issue("C", "2027-02-01", 25000, coupon("2027-01-01", "2027-02-01", 860)),
	})
	if err != nil {
		return kit.Portfolio{}, kit.Catalog{}, kit.Params{}, err
	}
	base, err := kit.NewPortfolio(map[string]int64{"A": 10, "C": 4})
	return base, catalog, params, err
}

func comparisonPurchase(base kit.Portfolio, id string) (kit.Portfolio, error) {
	// The fictional RUB 29,000 budget buys 29 bonds at RUB 1,000 each.
	addition, err := kit.NewPortfolio(map[string]int64{id: 29})
	if err != nil {
		return kit.Portfolio{}, err
	}
	return base.WithAdded(addition)
}

func report(label string, portfolio kit.Portfolio, catalog kit.Catalog, params kit.Params) error {
	paid, err := cashflow.Calculate(portfolio, catalog, params)
	if err != nil {
		return err
	}
	earned, err := income.Calculate(portfolio, catalog, params)
	if err != nil {
		return err
	}
	coupons := paid.Coupons()
	fmt.Printf("%s: coupons=%d cash=%d income=%d\n", label, paid.Totals.Coupons, paid.Totals.Total, earned.Total)
	for _, warning := range paid.Warnings {
		fmt.Printf("payment %s %s %s through %s\n", warning.Code, warning.BondID, warning.Period.From, warning.Period.To)
	}
	for _, warning := range earned.Warnings {
		fmt.Printf("income %s %s %s through %s\n", warning.Code, warning.BondID, warning.Period.From, warning.Period.To)
	}
	if coupons.Complete && earned.Complete {
		paidStats, err := stats.Calculate(coupons)
		if err != nil {
			return err
		}
		incomeStats, err := stats.Calculate(earned.Series(), stats.FullPeriodsOnly())
		if err != nil {
			return err
		}
		fmt.Printf("monthly averages: coupons=%d income=%d\n", paidStats.Average, incomeStats.Average)
	}
	return nil
}

func compare() error {
	base, catalog, params, err := comparisonInputs(true, kit.Amount(1200))
	if err != nil {
		return err
	}
	if err := report("Baseline", base, catalog, params); err != nil {
		return err
	}
	for _, id := range []string{"A", "B"} {
		candidate, err := comparisonPurchase(base, id)
		if err != nil {
			return err
		}
		if err := report("Add "+id, candidate, catalog, params); err != nil {
			return err
		}
	}
	_, incomplete, _, err := comparisonInputs(false, nil)
	if err != nil {
		return err
	}
	withB, err := comparisonPurchase(base, "B")
	if err != nil {
		return err
	}
	return report("Add B without April coupon", withB, incomplete, params)
}

func main() {
	if err := compare(); err != nil {
		panic(err)
	}
}
```

```text
Baseline: coupons=57440 cash=157440 income=30440
monthly averages: coupons=19147 income=10147
Add A: coupons=214040 cash=314040 income=108740
monthly averages: coupons=71347 income=36247
Add B: coupons=127040 cash=227040 income=134840
monthly averages: coupons=42347 income=44947
Add B without April coupon: coupons=127040 cash=227040 income=100040
income accrual_gap B 2027-03-01 through 2027-03-31
```

Adding A produces RUB 870 more in paid coupons. Each B earns RUB 36 in the quarter and each A earns RUB 27, so buying 29 B produces RUB 261 more in accrued income. B’s March coupon is paid in April and therefore contributes only to accrued income in Q1. Omitting that coupon leaves RUB 1,270.40 of complete Q1 coupon payments and RUB 1,000.40 of known income, with an accrual gap confined to March.

</details>

## Calculation rules

- Amounts are whole kopecks. The catalog holds amounts per bond. The engines calculate amounts for the number of whole bonds in the portfolio.
- Request bounds are inclusive. Scheduled cash flow uses payment dates. Gross coupon income uses actual civil days within each supplied coupon period, including its start and excluding its end. Load every overlapping period, including coupons paid after the request ends. Principal has no effect on income.
- Both engines return known subtotals and warnings for incomplete data. A nil amount is unknown, while a pointer to zero is a known zero. Payment coverage and accrual coverage are independent. Clipped calendar periods are flagged separately from incomplete data.
- Use `stats.Calculate` on a chosen series. It gives each selected interval equal weight and returns an error if any selected interval is incomplete. `stats.FullPeriodsOnly()` skips clipped intervals. `TotalOnly` calculates totals without interval or line-item detail.
- The caller supplies payment dates, accrual bounds and quantities, and determines payment entitlement in the application. Keep contractual coupons available for income calculations when preparing an entitlement-specific payment view. BondKit uses the Go standard library. Accrued interest paid at purchase, prices, taxes and market data are outside the calculation.

## Migrating from v0.1

1. Replace the `bond` import with `github.com/ohmybonds/bondkit`. Build a `Portfolio` from quantities by issue ID and a separate `Catalog` of issues. Map coupon events to `bondkit.Coupon{PaymentDate: date, Amount: amount}`, supplying both verified accrual bounds when available. Map principal events to `bondkit.Repayment{PaymentDate: date, Type: kind, Amount: amount}`, and rename `Coverage` to `PaymentCoverage`.
2. Call `cashflow.Calculate(portfolio, catalog, params)` and use the returned `Result`. Keep the old `AsOf` cutoff and actual credits, including closed positions, in your application. For an inclusive mixed period, include actual receipts strictly before the cutoff. Project the period from the cutoff through the end, intersected with the requested bounds, and merge once in the application. Skip the projection if that intersection is empty.
3. Replace embedded coupon statistics with `stats.Calculate(result.Coupons())`. Check warnings and completeness separately from errors. Use `errors.Is` with `bondkit.ErrInvalidInput` or `bondkit.ErrOverflow`; `errors.As` can expose the invalid field, issue and date through `*bondkit.ValidationError`.

## License

[MIT](LICENSE)
