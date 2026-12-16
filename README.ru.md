# BondKit

BondKit — библиотека на Go для расчёта денежных потоков портфеля облигаций. Она строит помесячный календарь выплат по позициям, расписаниям и, если они доступны, данным о фактических зачислениях. Текущая версия поддерживает рублёвые облигации.

[English](README.md)

## Установка

Требуется Go 1.23 или новее. Выполните команду в своём Go-модуле.

```sh
go get github.com/ohmybonds/bondkit@v0.1.0
```

[API пакета bond](https://pkg.go.dev/github.com/ohmybonds/bondkit/bond) · [API пакета cashflow](https://pkg.go.dev/github.com/ohmybonds/bondkit/cashflow) · [Спецификация расчёта денежных потоков](openspec/specs/bond-cashflow/spec.md)

## Пример

У двух вымышленных выпусков дата купона приходится на 10 марта. По двум бумагам первого выпуска ожидается по 25 000 копеек. По второму выпуску известна только дата.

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

В марте календарь сохраняет известные 500 ₽ и отмечает итог как неполный. За запрошенные дни апреля подтверждён ноль. Если для `DEMO-A` передать `Coverage: nil`, появится также предупреждение `schedule_gap` за 10 марта — 5 апреля. Известная мартовская сумма сохранится.

## Правила расчёта

- Все суммы выражены в целых копейках (100 копеек = 1 ₽). Сумма прогноза задаётся на одну бумагу и умножается на количество в штуках. Для факта передаётся вся сумма, зачисленная по позиции.
- Обе границы периода включены. `AsOf` означает начало дня оценки. Для более ранних дат используются только фактические зачисления, в том числе по закрытым позициям. Прогноз начинается с `AsOf`. Календарь содержит все затронутые месяцы, включая пустые. `PartialPeriod` отмечает обрезанный месяц, `Complete` — полноту данных.
- `nil` в сумме события означает неизвестную сумму, указатель на ноль — подтверждённый ноль. Укажите покрытие расписания и истории за даты, для которых полнота подтверждена. При пробелах расчёт возвращает предупреждения и сохраняет известные суммы. Предупреждения о конкретной выплате содержат её тип.
- Итоги месяца и периода разделяют фактические поступления и прогноз, а также купоны, промежуточный возврат номинала (амортизацию) и окончательное погашение. В купонную статистику входят только купонные выплаты, все строки календаря имеют одинаковый вес.
- Вызывающий код передаёт даты платежей и зачислений, объединяет позиции по выпускам и определяет право держателя на выплату. Расчёт выполняется локально средствами стандартной библиотеки Go. Накопленный купонный доход (НКД), налоги и рыночные данные находятся за пределами расчёта.

Для классификации ошибок используйте `errors.Is` с `cashflow.ErrInvalidRequest` или `cashflow.ErrOverflow`. Через `errors.As` доступны поле, выпуск и дата, если они известны.

## Лицензия

[MIT](LICENSE)
