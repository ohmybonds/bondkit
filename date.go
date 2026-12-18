package bondkit

import (
	"cmp"
	"fmt"
	"strconv"
	"time"
)

const maxYear = 9999

// Date is a Gregorian civil date with a year from 1 to 9999.
// The zero value is invalid.
type Date struct {
	year  int
	month time.Month
	day   int
}

// NewDate validates the year, month, and day and returns a Date.
func NewDate(year int, month time.Month, day int) (Date, error) {
	if year < 1 || year > maxYear || month < time.January || month > time.December || day < 1 || day > 31 {
		return Date{}, &ValidationError{Field: "Date", Problem: "invalid civil date"}
	}
	if time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Day() != day {
		return Date{}, &ValidationError{Field: "Date", Problem: "invalid civil date"}
	}
	return Date{year, month, day}, nil
}

// ParseDate parses a Gregorian civil date in strict YYYY-MM-DD format.
func ParseDate(s string) (Date, error) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return Date{}, &ValidationError{Field: "Date", Problem: "expected YYYY-MM-DD"}
	}
	for i := range len(s) {
		if i != 4 && i != 7 && (s[i] < '0' || s[i] > '9') {
			return Date{}, &ValidationError{Field: "Date", Problem: "expected YYYY-MM-DD"}
		}
	}
	year, _ := strconv.Atoi(s[:4])
	month, _ := strconv.Atoi(s[5:7])
	day, _ := strconv.Atoi(s[8:])
	return NewDate(year, time.Month(month), day)
}

// MustDate parses a constant date and panics if it is invalid. Use ParseDate for external input.
func MustDate(s string) Date {
	d, err := ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

// Valid reports whether d is a valid civil date.
func (d Date) Valid() bool { return d.year != 0 }

// Year returns the calendar year.
func (d Date) Year() int { return d.year }

// Month returns the calendar month.
func (d Date) Month() time.Month { return d.month }

// Compare returns -1, 0, or +1 according to the chronological order of d and other.
func (d Date) Compare(other Date) int {
	if c := cmp.Compare(d.year, other.year); c != 0 {
		return c
	}
	if c := cmp.Compare(d.month, other.month); c != 0 {
		return c
	}
	return cmp.Compare(d.day, other.day)
}

// AddDays returns the date shifted by the given number of calendar days.
// It returns the zero Date if d is invalid or the result is out of range.
func (d Date) AddDays(days int) Date {
	if !d.Valid() || days < -366*maxYear || days > 366*maxYear {
		return Date{}
	}
	year, month, day := time.Date(d.year, d.month, d.day+days, 0, 0, 0, 0, time.UTC).Date()
	if year < 1 || year > maxYear {
		return Date{}
	}
	return Date{year, month, day}
}

// String returns the date in YYYY-MM-DD format.
func (d Date) String() string { return fmt.Sprintf("%04d-%02d-%02d", d.year, d.month, d.day) }

// Period is an inclusive range of civil dates.
type Period struct {
	From, To Date
}

// Valid reports whether both bounds are valid and From is on or before To.
func (p Period) Valid() bool {
	return p.From.Valid() && p.To.Valid() && p.From.Compare(p.To) <= 0
}

// Contains reports whether d belongs to the inclusive period.
func (p Period) Contains(d Date) bool {
	return p.Valid() && d.Valid() && p.From.Compare(d) <= 0 && p.To.Compare(d) >= 0
}

// CalendarMonths returns n full months starting on the first day of the anchor month.
func CalendarMonths(anchor Date, n int) (Period, error) {
	if !anchor.Valid() || n <= 0 || n > (maxYear-anchor.year)*12+13-int(anchor.month) {
		return Period{}, &ValidationError{Field: "Period", Problem: "invalid calendar month range"}
	}
	year, month, day := time.Date(anchor.year, anchor.month+time.Month(n), 0, 0, 0, 0, 0, time.UTC).Date()
	return Period{Date{anchor.year, anchor.month, 1}, Date{year, month, day}}, nil
}

// CalendarYear returns January 1 through December 31 of the given year.
func CalendarYear(year int) (Period, error) {
	start, err := NewDate(year, time.January, 1)
	if err != nil {
		return Period{}, err
	}
	return CalendarMonths(start, 12)
}
