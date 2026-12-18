# BondKit

BondKit рассчитывает плановые выплаты и начисленный купонный доход по портфелю рублёвых облигаций до налогов. Оба расчёта используют одинаковые фиксированные позиции и переданный вызывающим кодом каталог.

[English](README.md)

## Установка

Требуется Go 1.23 или новее. Выполните команду в своём Go-модуле.

```sh
go get github.com/ohmybonds/bondkit@v0.2.0
```

[Корневой API](https://pkg.go.dev/github.com/ohmybonds/bondkit) · [Выплаты](https://pkg.go.dev/github.com/ohmybonds/bondkit/cashflow) · [Доход](https://pkg.go.dev/github.com/ohmybonds/bondkit/income) · [Статистика](https://pkg.go.dev/github.com/ohmybonds/bondkit/stats) · [OpenSpec](openspec)

## Быстрый старт

Календарь учитывает выплату в день платежа, а купонный доход распределяется по дням начисления. За 31 января облигация приносит 100 копеек начисленного дохода, а купон выплачивается 1 февраля.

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
<summary>Сравнение покупок на 29 000 ₽</summary>

Сравним две вымышленные покупки от одного базового портфеля в первом квартале 2027 года. Бюджета 29 000 ₽ хватает на 29 облигаций по 1 000 ₽. Все суммы в выводе указаны в копейках.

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

Покупка A даёт на 870 ₽ больше выплаченных купонов. За квартал каждая B начисляет 36 ₽, а каждая A — 27 ₽, поэтому покупка 29 B даёт на 261 ₽ больше начисленного дохода. Мартовский купон B выплачивается в апреле и в первом квартале учитывается только в начисленном доходе. Если его убрать, квартальные купонные выплаты остаются полными и составляют 1 270,40 ₽. Известный доход составляет 1 000,40 ₽, а пробел охватывает только март.

</details>

## Правила расчёта

- Все суммы выражены в целых копейках. В каталоге указаны суммы на одну бумагу. Библиотека учитывает количество бумаг в портфеле.
- Обе границы запроса включены. Плановые выплаты учитываются по датам платежей, а купонный доход — по календарным дням внутри купонного периода, включая начало и исключая конец. Передайте все пересекающиеся купонные периоды, даже если купон выплачивается после конца запроса. Возврат номинала не влияет на доход.
- Оба расчёта сохраняют известные суммы и возвращают предупреждения о пробелах. `nil` означает неизвестную сумму, указатель на ноль — известный ноль. Полнота выплат и начислений проверяется отдельно. Обрезанные календарные интервалы отмечаются отдельно от неполных данных.
- `stats.Calculate` обрабатывает выбранный ряд. У интервалов одинаковый вес. Если среди выбранных интервалов есть неполный, функция возвращает ошибку. `stats.FullPeriodsOnly()` исключает обрезанные интервалы. `TotalOnly` возвращает итоги без интервалов и строк детализации.
- Вызывающий код передаёт даты платежей, границы начислений и количество бумаг, а право на выплату определяет в приложении. Если приложение фильтрует выплаты по праву держателя, сохраните договорные купоны для расчёта дохода. BondKit использует стандартную библиотеку Go. НКД, уплаченный при покупке, цены, налоги и рыночные данные находятся за пределами расчёта.

## Переход с v0.1

1. Замените импорт `bond` на `github.com/ohmybonds/bondkit`. Соберите `Portfolio` из количеств по выпускам и отдельный `Catalog` с расписаниями. Купонные события переносите в `bondkit.Coupon{PaymentDate: date, Amount: amount}`, добавляя обе границы начисления, если они подтверждены. Возврат номинала переносите в `bondkit.Repayment{PaymentDate: date, Type: kind, Amount: amount}`, а `Coverage` замените на `PaymentCoverage`.
2. Вызовите `cashflow.Calculate(portfolio, catalog, params)` и используйте возвращённый `Result`. Дату отсечения, ранее `AsOf`, и фактические зачисления, включая закрытые позиции, храните в приложении. Для смешанного периода берите факт строго до даты отсечения, а прогноз — с даты отсечения включительно в пределах запроса. Объедините результаты один раз в приложении. Если прогнозная часть пуста, пропустите её расчёт.
3. Вместо встроенной купонной статистики используйте `stats.Calculate(result.Coupons())`. Проверяйте предупреждения и полноту отдельно от ошибок. Для `errors.Is` используйте `bondkit.ErrInvalidInput` и `bondkit.ErrOverflow`. Через `errors.As` и `*bondkit.ValidationError` можно получить поле, выпуск и дату, если они известны.

## Лицензия

[MIT](LICENSE)
