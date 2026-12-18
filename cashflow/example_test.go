package cashflow_test

import (
	"fmt"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
)

func ExampleCalculate_quickStart() {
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
	// Output:
	// Coupon payments: 0 kopecks
	// Accrued coupon income: 100 kopecks
}

func ExampleCalculate() {
	start := kit.MustDate("2028-03-10")
	end := kit.MustDate("2028-04-05")
	maturity := kit.MustDate("2028-12-15")
	p := kit.Period{From: start, To: end}
	holdings, err := kit.NewPortfolio(map[string]int64{"DEMO-A": 2, "DEMO-B": 1})
	if err != nil {
		panic(err)
	}
	catalog, err := kit.NewCatalog([]kit.Bond{
		{ID: "DEMO-A", Currency: "RUB", Maturity: maturity, PaymentCoverage: &p,
			Coupons: []kit.Coupon{{PaymentDate: start, Amount: kit.Amount(25000)}}},
		{ID: "DEMO-B", Currency: "RUB", Maturity: maturity, PaymentCoverage: &p,
			Coupons: []kit.Coupon{{PaymentDate: start}}},
	})
	if err != nil {
		panic(err)
	}
	flow, err := cashflow.Calculate(holdings, catalog, kit.Params{Period: p})
	if err != nil {
		panic(err)
	}
	for _, interval := range flow.Coupons().Intervals {
		fmt.Printf("%s — %s: %d known kopecks, complete=%t\n",
			interval.Period.From, interval.Period.To, interval.Amount, interval.Complete)
	}
	for _, warning := range flow.Warnings {
		fmt.Printf("%s %s %s\n", warning.Code, warning.BondID, warning.Period.From)
	}
	// Output:
	// 2028-03-10 — 2028-03-31: 50000 known kopecks, complete=false
	// 2028-04-01 — 2028-04-05: 0 known kopecks, complete=true
	// unknown_amount DEMO-B 2028-03-10
}
