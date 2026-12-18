package bondkit

import (
	"errors"
	"math"
	"testing"
)

func TestMoney(t *testing.T) {
	tests := []struct {
		name     string
		run      func() (Money, error)
		want     Money
		overflow bool
	}{
		{"zero", func() (Money, error) { return Money(0).Mul(40) }, 0, false},
		{"addition at the limit", func() (Money, error) { return Money(math.MaxInt64 - 1).Add(1) }, math.MaxInt64, false},
		{"addition overflow", func() (Money, error) { return Money(math.MaxInt64).Add(1) }, 0, true},
		{"multiplication overflow", func() (Money, error) { return Money(math.MinInt64).Mul(-1) }, 0, true},
		{"half a kopeck", func() (Money, error) { return Money(1).Average(2) }, 1, false},
		{"negative halfway value", func() (Money, error) { return Money(-3).Average(2) }, -1, false},
		{"average at the limit", func() (Money, error) { return Money(math.MaxInt64).Average(2) }, 1 << 62, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.run()
			if got != tt.want || (tt.overflow && !errors.Is(err, ErrOverflow)) || (!tt.overflow && err != nil) {
				t.Fatalf("got (%d, %v), want %d, overflow=%t", got, err, tt.want, tt.overflow)
			}
		})
	}
	if _, err := Money(0).Average(0); err == nil {
		t.Fatal("accepted a zero divisor")
	}
}
