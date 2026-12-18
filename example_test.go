package bondkit_test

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

func Example() {
	if err := compare(); err != nil {
		panic(err)
	}
	// Output:
	// Baseline: coupons=57440 cash=157440 income=30440
	// monthly averages: coupons=19147 income=10147
	// Add A: coupons=214040 cash=314040 income=108740
	// monthly averages: coupons=71347 income=36247
	// Add B: coupons=127040 cash=227040 income=134840
	// monthly averages: coupons=42347 income=44947
	// Add B without April coupon: coupons=127040 cash=227040 income=100040
	// income accrual_gap B 2027-03-01 through 2027-03-31
}
