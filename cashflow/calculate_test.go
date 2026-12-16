package cashflow_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ohmybonds/bondkit/bond"
	"github.com/ohmybonds/bondkit/cashflow"
)

func date(year int, month time.Month, day int) bond.Date {
	d, err := bond.NewDate(year, month, day)
	if err != nil {
		panic(err)
	}
	return d
}

func amount(n bond.Money) *bond.Money { return &n }

func period(from, to bond.Date) bond.Period {
	return bond.Period{From: from, To: to}
}

func position(id string, quantity int64, maturity bond.Date, coverage *bond.Period, events ...bond.Event) bond.Position {
	return bond.Position{Bond: bond.Bond{ID: id, Currency: "RUB", Maturity: maturity, Coverage: coverage, Events: events}, Quantity: quantity}
}

func calculate(t *testing.T, req cashflow.Request) cashflow.Flow {
	t.Helper()
	flow, err := cashflow.Calculate(req)
	if err != nil {
		t.Fatal(err)
	}
	return flow
}

func TestInvalidRequest(t *testing.T) {
	day := date(2028, time.January, 15)
	next := day.AddDays(1)
	for _, tt := range []struct {
		name, field, id string
		date            bond.Date
		change          func(*cashflow.Request)
	}{
		{name: "valuation date", field: "AsOf", change: func(r *cashflow.Request) { r.AsOf = bond.Date{} }},
		{name: "reversed period", field: "Period", change: func(r *cashflow.Request) { r.Period = period(next, day) }},
		{name: "missing ID", field: "Positions.Bond.ID", change: func(r *cashflow.Request) { r.Positions[0].Bond.ID = " " }},
		{name: "quantity", field: "Positions.Quantity", id: "A", change: func(r *cashflow.Request) { r.Positions[0].Quantity = 0 }},
		{name: "duplicate issue", field: "Positions.Bond.ID", id: "A", change: func(r *cashflow.Request) { r.Positions = append(r.Positions, r.Positions[0]) }},
		{name: "currency", field: "Positions.Bond.Currency", id: "A", change: func(r *cashflow.Request) { r.Positions[0].Bond.Currency = "USD" }},
		{name: "negative amount", field: "Positions.Bond.Events.AmountPerBond", id: "A", date: day, change: func(r *cashflow.Request) {
			r.Positions[0].Bond.Events[0].AmountPerBond = amount(-1)
		}},
		{name: "duplicate event", field: "Positions.Bond.Events", id: "A", date: day, change: func(r *cashflow.Request) {
			b := &r.Positions[0].Bond
			b.Events = append(b.Events, b.Events[0])
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := cashflow.Request{AsOf: day, Period: period(day, next), Positions: []bond.Position{
				position("A", 1, next, nil, bond.Event{Date: day, Type: bond.Coupon, AmountPerBond: amount(100)}),
			}}
			tt.change(&req)
			got, err := cashflow.Calculate(req)
			var detail *cashflow.Error
			if !errors.Is(err, cashflow.ErrInvalidRequest) || !errors.As(err, &detail) ||
				detail.Field != tt.field || detail.BondID != tt.id || detail.Date != tt.date {
				t.Fatalf("expected error in %s for %q on %v, got %v", tt.field, tt.id, tt.date, err)
			}
			if !reflect.DeepEqual(got, cashflow.Flow{}) {
				t.Fatalf("returned a partial result: %+v", got)
			}
		})
	}
}

func TestForecastCalendar(t *testing.T) {
	first := date(2028, time.January, 15)
	last := date(2028, time.March, 10)
	coverage := period(first, last)
	maturity := date(2028, time.December, 31)
	req := cashflow.Request{AsOf: first, Period: coverage, Positions: []bond.Position{
		position("TEST-GOV", 2, maturity, &coverage,
			bond.Event{Date: first.AddDays(-1), Type: bond.Coupon, AmountPerBond: amount(700)},
			bond.Event{Date: first, Type: bond.Coupon, AmountPerBond: amount(1235)},
			bond.Event{Date: last, Type: bond.Coupon, AmountPerBond: amount(110)},
			bond.Event{Date: last.AddDays(1), Type: bond.Coupon, AmountPerBond: amount(800)}),
		position("TEST-CORP", 3, maturity, &coverage,
			bond.Event{Date: first, Type: bond.Coupon, AmountPerBond: amount(410)}),
	}}
	got := calculate(t, req)
	if len(got.Months) != 3 {
		t.Fatalf("expected three months, got %d", len(got.Months))
	}
	jan, feb, mar := got.Months[0], got.Months[1], got.Months[2]
	if jan.Period != period(first, date(2028, time.January, 31)) || !jan.PartialPeriod ||
		jan.Expected.Coupons != 3700 || len(jan.Payments) != 2 {
		t.Fatalf("unexpected January forecast: %+v", jan)
	}
	for i, want := range []struct {
		id string
		n  bond.Money
	}{{"TEST-CORP", 1230}, {"TEST-GOV", 2470}} {
		p := jan.Payments[i]
		if p.BondID != want.id || p.Date != first || p.Source != cashflow.SourceExpected ||
			p.Amount == nil || *p.Amount != want.n {
			t.Errorf("unexpected payment: %+v", p)
		}
	}
	if feb.Period != period(date(2028, time.February, 1), date(2028, time.February, 29)) ||
		feb.PartialPeriod || len(feb.Payments) != 0 || feb.Expected != (cashflow.Totals{}) {
		t.Errorf("unexpected empty February: %+v", feb)
	}
	if mar.Period != period(date(2028, time.March, 1), last) || !mar.PartialPeriod ||
		len(mar.Payments) != 1 || mar.Payments[0].Date != last || mar.Expected.Coupons != 220 {
		t.Errorf("unexpected March forecast: %+v", mar)
	}
	req.Positions[0], req.Positions[1] = req.Positions[1], req.Positions[0]
	if again := calculate(t, req); !reflect.DeepEqual(got, again) {
		t.Fatal("position order changed the result")
	}
}

func TestOneDayAtYearEnd(t *testing.T) {
	last := date(2027, time.December, 31)
	next := last.AddDays(1)
	p := period(last, last)
	got := calculate(t, cashflow.Request{AsOf: last, Period: p, Positions: []bond.Position{
		position("BOUNDARY", 1, next.AddDays(1), &p,
			bond.Event{Date: last, Type: bond.Coupon, AmountPerBond: amount(1)},
			bond.Event{Date: next, Type: bond.Coupon, AmountPerBond: amount(2)}),
	}})
	if len(got.Months) != 1 || got.Months[0].Period != p ||
		len(got.Months[0].Payments) != 1 || got.Months[0].Expected.Coupons != 1 {
		t.Fatalf("unexpected single-day result: %+v", got)
	}
}

func TestHistoryAndForecast(t *testing.T) {
	from := date(2028, time.January, 1)
	asOf := date(2028, time.January, 15)
	to := date(2028, time.January, 31)
	coverage := period(from, to)
	past := date(2028, time.January, 10)
	req := cashflow.Request{AsOf: asOf, Period: coverage, Positions: []bond.Position{
		position("PURCHASE", 25, to.AddDays(1), &coverage,
			bond.Event{Date: past, Type: bond.Coupon, AmountPerBond: amount(10000)},
			bond.Event{Date: date(2028, time.January, 25), Type: bond.Coupon, AmountPerBond: amount(10000)}),
	}, History: &cashflow.History{
		Coverage: &coverage,
		Receipts: []cashflow.Receipt{{BondID: "PURCHASE", Date: past, Type: bond.Coupon, Amount: 500000}},
	}}
	for _, tt := range []struct {
		quantity           int64
		received, expected bond.Money
		rows               int
	}{
		{25, 500000, 250000, 2},
		{26, 500000, 260000, 2},
		{26, 0, 260000, 1},
	} {
		req.Positions[0].Quantity = tt.quantity
		if tt.received == 0 {
			req.History = nil
		}
		jan := calculate(t, req).Months[0]
		if jan.Received.Coupons != tt.received || jan.Expected.Coupons != tt.expected || len(jan.Payments) != tt.rows {
			t.Fatalf("unexpected result for %d bonds: %+v", tt.quantity, jan)
		}
		if tt.received != 0 {
			p := jan.Payments[0]
			if p.Date != past || p.Quantity != 0 || p.Source != cashflow.SourceReceived || p.Amount == nil || *p.Amount != tt.received {
				t.Fatalf("unexpected receipt line item: %+v", p)
			}
		}
	}
}

func TestClosedPositionHistory(t *testing.T) {
	day := date(2028, time.January, 10)
	p := period(day, day)
	req := cashflow.Request{AsOf: day.AddDays(1), Period: p, History: &cashflow.History{
		Coverage: &p,
		Receipts: []cashflow.Receipt{{BondID: "CLOSED", Date: day, Type: bond.Redemption, Amount: 51000}},
	}}
	got := calculate(t, req).Months[0]
	if got.Received.Redemptions != 51000 || got.Expected != (cashflow.Totals{}) ||
		len(got.Payments) != 1 || got.Payments[0].BondID != "CLOSED" {
		t.Fatalf("unexpected history for a closed position: %+v", got)
	}
}

func TestInvalidHistory(t *testing.T) {
	asOf := date(2028, time.January, 15)
	past := asOf.AddDays(-1)
	receipt := cashflow.Receipt{BondID: "HISTORY", Date: past, Type: bond.Coupon, Amount: 500}
	for _, tt := range []struct {
		name, field string
		receipts    []cashflow.Receipt
	}{
		{"receipt on the valuation date", "History.Receipts.Date", []cashflow.Receipt{{BondID: receipt.BondID, Date: asOf, Type: receipt.Type}}},
		{"future receipt", "History.Receipts.Date", []cashflow.Receipt{{BondID: receipt.BondID, Date: asOf.AddDays(1), Type: receipt.Type}}},
		{"duplicate receipt", "History.Receipts", []cashflow.Receipt{receipt, receipt}},
		{"negative amount", "History.Receipts.Amount", []cashflow.Receipt{{BondID: receipt.BondID, Date: past, Type: receipt.Type, Amount: -1}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cashflow.Calculate(cashflow.Request{
				AsOf: asOf, Period: period(past, asOf), History: &cashflow.History{Receipts: tt.receipts},
			})
			var detail *cashflow.Error
			if !errors.Is(err, cashflow.ErrInvalidRequest) || !errors.As(err, &detail) ||
				detail.Field != tt.field || detail.BondID != receipt.BondID || !detail.Date.Valid() ||
				!reflect.DeepEqual(got, cashflow.Flow{}) {
				t.Fatalf("unexpected history error: flow %+v, error %v", got, err)
			}
		})
	}
}
