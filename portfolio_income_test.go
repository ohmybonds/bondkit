package bondkit_test

import (
	"errors"
	"reflect"
	"testing"

	kit "github.com/ohmybonds/bondkit"
	"github.com/ohmybonds/bondkit/cashflow"
	"github.com/ohmybonds/bondkit/income"
	"github.com/ohmybonds/bondkit/stats"
)

func intervalAmounts(series kit.Series) []kit.Money {
	var amounts []kit.Money
	for _, interval := range series.Intervals {
		amounts = append(amounts, interval.Amount)
	}
	return amounts
}

func TestPortfolioIncomeComparison(t *testing.T) {
	base, catalog, params, err := comparisonInputs(true, kit.Amount(1200))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		id                                       string
		coupons, accruals                        []kit.Money
		paid, earned, averagePaid, averageEarned kit.Money
	}{
		{"", []kit.Money{54000, 3440, 0}, []kit.Money{12740, 8400, 9300}, 57440, 30440, 19147, 10147},
		{"A", []kit.Money{210600, 3440, 0}, []kit.Money{39710, 32760, 36270}, 214040, 108740, 71347, 36247},
		{"B", []kit.Money{54000, 38240, 34800}, []kit.Money{47540, 43200, 44100}, 127040, 134840, 42347, 44947},
	}
	var paidA, paidB, earnedA, earnedB kit.Money
	for _, tc := range tests {
		p := base
		if tc.id != "" {
			p, err = comparisonPurchase(base, tc.id)
			if err != nil {
				t.Fatal(err)
			}
		}
		paid, err := cashflow.Calculate(p, catalog, params)
		if err != nil {
			t.Fatal(err)
		}
		earned, err := income.Calculate(p, catalog, params)
		if err != nil {
			t.Fatal(err)
		}
		if !paid.Complete || !earned.Complete || len(paid.Warnings) != 0 || len(earned.Warnings) != 0 ||
			paid.Totals != (cashflow.Totals{Coupons: tc.paid, Redemptions: 100000, Total: tc.paid + 100000}) || earned.Total != tc.earned ||
			!reflect.DeepEqual(intervalAmounts(paid.Coupons()), tc.coupons) ||
			!reflect.DeepEqual(intervalAmounts(earned.Series()), tc.accruals) ||
			!reflect.DeepEqual(intervalAmounts(paid.Redemptions()), []kit.Money{0, 100000, 0}) {
			t.Fatalf("%q: paid %+v, earned %+v", tc.id, paid, earned)
		}
		paidStats, err := stats.Calculate(paid.Coupons())
		if err != nil || paidStats.Average != tc.averagePaid || paidStats.Count != 3 || paidStats.Total != tc.paid {
			t.Fatalf("%q: coupon stats %+v, %v", tc.id, paidStats, err)
		}
		earnedStats, err := stats.Calculate(earned.Series(), stats.FullPeriodsOnly())
		if err != nil || earnedStats.Average != tc.averageEarned || earnedStats.Count != 3 || earnedStats.Total != tc.earned {
			t.Fatalf("%q: income stats %+v, %v", tc.id, earnedStats, err)
		}
		quarter := params
		quarter.Granularity = kit.Quarterly
		paidQuarter, err := cashflow.Calculate(p, catalog, quarter)
		if err != nil || !reflect.DeepEqual(intervalAmounts(paidQuarter.TotalPayments()), []kit.Money{tc.paid + 100000}) {
			t.Fatalf("%q: quarterly paid %+v, %v", tc.id, paidQuarter, err)
		}
		earnedQuarter, err := income.Calculate(p, catalog, quarter)
		if err != nil || !reflect.DeepEqual(intervalAmounts(earnedQuarter.Series()), []kit.Money{tc.earned}) {
			t.Fatalf("%q: quarterly earned %+v, %v", tc.id, earnedQuarter, err)
		}
		switch tc.id {
		case "A":
			paidA, earnedA = paid.Totals.Coupons, earned.Total
		case "B":
			paidB, earnedB = paid.Totals.Coupons, earned.Total
		}
	}
	if paidA-paidB != 87000 || earnedB-earnedA != 26100 || base.Quantity("A") != 10 || base.Contains("B") {
		t.Fatalf("unexpected comparison: paid %d/%d, earned %d/%d, baseline %v", paidA, paidB, earnedA, earnedB, base.Holdings())
	}
}

func TestPortfolioIncomeMissingAprilCoupon(t *testing.T) {
	march := kit.Period{From: kit.MustDate("2027-03-01"), To: kit.MustDate("2027-03-31")}
	var baseline cashflow.Result
	for _, tc := range []struct {
		name                  string
		includeApril          bool
		amount                *kit.Money
		code                  kit.WarningCode
		wantIncome, wantMarch kit.Money
	}{
		{"omitted", false, nil, kit.AccrualGap, 100040, 9300},
		{"unknown", true, nil, kit.UnknownAmount, 100040, 9300},
		{"restored", true, kit.Amount(1200), "", 134840, 44100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, catalog, params, err := comparisonInputs(tc.includeApril, tc.amount)
			if err != nil {
				t.Fatal(err)
			}
			withB, err := comparisonPurchase(base, "B")
			if err != nil {
				t.Fatal(err)
			}
			paid, err := cashflow.Calculate(withB, catalog, params)
			if err != nil || !paid.Coupons().Complete || len(paid.Warnings) != 0 || paid.Totals.Coupons != 127040 {
				t.Fatalf("coupon payment coverage changed: %+v, %v", paid, err)
			}
			if !baseline.Period.Valid() {
				baseline = paid
			} else if !reflect.DeepEqual(baseline, paid) {
				t.Fatalf("April changed Q1 scheduled payments: %+v", paid)
			}
			earned, err := income.Calculate(withB, catalog, params)
			if err != nil {
				t.Fatal(err)
			}
			series := earned.Series()
			wantComplete := tc.code == ""
			if earned.Total != tc.wantIncome || earned.Complete != wantComplete || series.Complete != wantComplete ||
				!reflect.DeepEqual(intervalAmounts(series), []kit.Money{47540, 43200, tc.wantMarch}) ||
				!series.Intervals[0].Complete || !series.Intervals[1].Complete || series.Intervals[2].Complete != wantComplete {
				t.Fatalf("unexpected accrued income: %+v", earned)
			}
			if wantComplete {
				if len(earned.Warnings) != 0 {
					t.Fatalf("restoring the amount left warnings: %+v", earned.Warnings)
				}
			} else {
				want := []kit.Warning{{Code: tc.code, BondID: "B", Period: march, PaymentType: kit.PaymentCoupon}}
				if !reflect.DeepEqual(earned.Warnings, want) {
					t.Fatalf("warnings %+v, want %+v", earned.Warnings, want)
				}
				if _, err := stats.Calculate(series); !errors.Is(err, stats.ErrIncompleteSeries) {
					t.Fatalf("statistics accepted incomplete accrued income: %v", err)
				}
			}
			unknownLines := 0
			for _, line := range earned.Accruals {
				if line.Amount == nil && line.AmountPerBond == nil && line.Period == march && line.BondID == "B" {
					unknownLines++
				}
			}
			if (tc.code == kit.UnknownAmount && unknownLines != 1) || (tc.code != kit.UnknownAmount && unknownLines != 0) {
				t.Fatalf("unexpected unknown lines: %+v", earned.Accruals)
			}
		})
	}
}
