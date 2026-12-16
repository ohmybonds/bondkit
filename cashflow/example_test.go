package cashflow_test

import (
	"fmt"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func ExampleCalculate() {
	start, _ := bond.NewDate(2028, time.March, 10)
	end, _ := bond.NewDate(2028, time.April, 5)
	maturity, _ := bond.NewDate(2028, time.December, 15)
	period := bond.Period{From: start, To: end}
	known := bond.Money(25000)
	flow, err := cashflow.Calculate(cashflow.Request{
		AsOf: start, Period: period,
		Positions: []bond.Position{
			{
				Bond: bond.Bond{
					ID: "DEMO-A", Currency: "RUB", Maturity: maturity, Coverage: &period,
					Events: []bond.Event{{Date: start, Type: bond.Coupon, AmountPerBond: &known}},
				},
				Quantity: 2,
			},
			{
				Bond: bond.Bond{
					ID: "DEMO-B", Currency: "RUB", Maturity: maturity, Coverage: &period,
					Events: []bond.Event{{Date: start, Type: bond.Coupon}},
				},
				Quantity: 1,
			},
		},
	})
	if err != nil {
		panic(err)
	}
	for _, month := range flow.Months {
		fmt.Printf("%s — %s: %d known kopecks, complete=%t\n",
			month.Period.From, month.Period.To, month.Expected.Coupons, month.Complete)
	}
	for _, warning := range flow.Warnings {
		fmt.Printf("%s %s %s\n", warning.Code, warning.BondID, warning.Period.From)
	}
	// Output:
	// 2028-03-10 — 2028-03-31: 50000 known kopecks, complete=false
	// 2028-04-01 — 2028-04-05: 0 known kopecks, complete=true
	// unknown_amount DEMO-B 2028-03-10
}
