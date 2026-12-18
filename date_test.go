package bondkit

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestDate(t *testing.T) {
	for _, tt := range []struct {
		year  int
		month time.Month
		day   int
		valid bool
	}{
		{2028, time.February, 29, true},
		{2027, time.February, 29, false},
		{2027, time.April, 31, false},
		{2027, 0, 1, false},
		{2027, time.January, 0, false},
	} {
		got, err := NewDate(tt.year, tt.month, tt.day)
		if got.Valid() != tt.valid || (err == nil) != tt.valid {
			t.Errorf("%d-%02d-%02d: date %v, error %v", tt.year, tt.month, tt.day, got, err)
		}
	}
}

func TestPeriod(t *testing.T) {
	dec, _ := NewDate(2027, time.December, 31)
	jan, _ := NewDate(2028, time.January, 1)
	mar, _ := NewDate(2028, time.March, 10)
	for _, tt := range []struct {
		period Period
		valid  bool
	}{
		{Period{jan, mar}, true},
		{Period{dec, dec}, true},
		{Period{dec, jan}, true},
		{Period{mar, jan}, false},
		{Period{Date{}, jan}, false},
	} {
		if tt.period.Valid() != tt.valid || tt.period.Contains(tt.period.From) != tt.valid || tt.period.Contains(tt.period.To) != tt.valid {
			t.Errorf("period %+v: expected valid=%t", tt.period, tt.valid)
		}
	}
	if got, err := CalendarMonths(dec, 3); err != nil || got.To.String() != "2028-02-29" {
		t.Errorf("three months starting in December: %+v, %v", got, err)
	}
	if _, err := CalendarMonths(dec, 0); err == nil {
		t.Error("accepted zero months")
	}
	if got, err := CalendarYear(2028); err != nil || got.From.String() != "2028-01-01" || got.To.String() != "2028-12-31" {
		t.Errorf("calendar year: %+v, %v", got, err)
	}
}

func ExampleCalendarMonths() {
	asOf, _ := NewDate(2027, time.January, 15)
	period, _ := CalendarMonths(asOf, 12)
	fmt.Println(period.From, period.To)
	// Output: 2027-01-01 2027-12-31
}

func TestParseDate(t *testing.T) {
	for _, raw := range []string{"2028-2-29", " 2028-02-29", "2028-02-29T00:00:00Z", "2027-02-29", "0000-01-01", "10000-01-01", "2028-+2-29"} {
		if got, err := ParseDate(raw); got.Valid() || !errors.Is(err, ErrInvalidInput) {
			t.Errorf("ParseDate(%q) = %v, %v", raw, got, err)
		}
	}
	for _, raw := range []string{"0001-01-01", "2028-02-29", "9999-12-31"} {
		if got := MustDate(raw); got.String() != raw {
			t.Errorf("MustDate(%q) = %v", raw, got)
		}
	}
	last := MustDate("9999-12-31")
	if got, err := CalendarMonths(last, 1); err != nil || got.To != last || last.AddDays(1).Valid() {
		t.Fatalf("final month: %v, %v", got, err)
	}
	if _, err := CalendarMonths(last, 2); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("calendar overflow: %v", err)
	}
}

func TestAmountReturnsIndependentPointers(t *testing.T) {
	a, b := Amount(0), Amount(0)
	*a = 10
	if *b != 0 {
		t.Fatal("Amount reused the same storage")
	}
}
