// Package bondkit defines shared types for RUB bond portfolio calculations.
package bondkit

import (
	"math"
)

// Money is an amount in whole kopecks (one hundredth of a ruble).
type Money int64

// Amount returns an independent pointer to a known amount, including zero.
func Amount(kopecks Money) *Money { return &kopecks }

// Add returns the sum or ErrOverflow.
func (m Money) Add(other Money) (Money, error) {
	if other > 0 && m > math.MaxInt64-other || other < 0 && m < math.MinInt64-other {
		return 0, ErrOverflow
	}
	return m + other, nil
}

// Mul multiplies m by n and checks for overflow.
func (m Money) Mul(n int64) (Money, error) {
	switch {
	case m > 0 && (n > math.MaxInt64/int64(m) || n < math.MinInt64/int64(m)):
		return 0, ErrOverflow
	case m < -1 && (n > math.MinInt64/int64(m) || n < math.MaxInt64/int64(m)):
		return 0, ErrOverflow
	case m == -1 && n == math.MinInt64:
		return 0, ErrOverflow
	}
	return m * Money(n), nil
}

// Average divides m by a positive n and rounds to the nearest kopeck.
// Halfway values round toward positive infinity.
func (m Money) Average(n int64) (Money, error) {
	if n <= 0 {
		return 0, &ValidationError{Field: "Divisor", Problem: "must be positive"}
	}
	q, r := m/Money(n), m%Money(n)
	if r > 0 && r >= Money(n)-r {
		q++
	} else if r < -Money(n)/2 {
		q--
	}
	return q, nil
}
