# BondKit

BondKit is a Go library for calculating bond portfolio cash flows. It builds a monthly payment calendar from holdings, payment schedules, and optional records of actual cash receipts. The current version supports RUB-denominated bonds.

[Русский](README.ru.md)

## Install

Go 1.23 or later. Run this in your Go module.

```sh
go get github.com/ohmybonds/bondkit@v0.1.0
```

[API for bond](https://pkg.go.dev/github.com/ohmybonds/bondkit/bond) · [API for cashflow](https://pkg.go.dev/github.com/ohmybonds/bondkit/cashflow) · [Cash-flow specification](openspec/specs/bond-cashflow/spec.md)

## Example

Two fictional issues have coupons due on March 10. Two bonds of the first issue pay 25,000 kopecks each. The second issue has a known payment date and an unknown amount.

```go
package main

import (
	"fmt"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func main() {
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
}
```

```text
2028-03-10 — 2028-03-31: 50000 known kopecks, complete=false
2028-04-01 — 2028-04-05: 0 known kopecks, complete=true
unknown_amount DEMO-B 2028-03-10
```

March retains the known RUB 500 and reports an incomplete total. April is a confirmed zero for the requested days. With `Coverage: nil` for `DEMO-A`, the result would also report a `schedule_gap` from March 10 through April 5. The known March amount would still be included.

## Calculation rules

- All amounts are whole kopecks (100 kopecks = RUB 1). Forecast amounts are supplied per bond and multiplied by the number of whole bonds. Actual receipts are supplied as total amounts already credited to the position.
- Both period bounds are inclusive. `AsOf` is the start of the valuation day. Only actual receipts are used before it, including receipts for closed positions. The forecast starts on `AsOf`. All intersecting months appear, including empty months. `PartialPeriod` identifies calendar clipping and `Complete` identifies data completeness.
- A nil event amount means unknown and a pointer to zero means a confirmed zero. Set schedule and history coverage to the periods for which dates or receipts are confirmed complete. A gap produces warnings and leaves known amounts in the result. Payment-specific warnings identify the payment type.
- Monthly and period totals separate actual receipts from forecasts and separate coupon payments, interim principal repayments (amortization), and final redemption. Coupon statistics use only coupon payments, with equal weight for every calendar row.
- The caller supplies payment and credit dates, aggregates positions by issue, and determines which scheduled payments the holder is entitled to receive. BondKit uses the Go standard library and calculates locally. Accrued interest, taxes, and market data are outside its scope.

Use `errors.Is` with `cashflow.ErrInvalidRequest` or `cashflow.ErrOverflow`, and `errors.As` for the field, issue, and date when available.

## License

[MIT](LICENSE)
