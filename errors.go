package bondkit

import (
	"errors"
	"fmt"
)

// ErrInvalidInput identifies invalid fields and contradictory inputs.
var ErrInvalidInput = errors.New("invalid input")

// ErrOverflow indicates that an amount or quantity is outside the int64 range.
var ErrOverflow = errors.New("integer overflow")

// ValidationError identifies an invalid field, with an issue ID and date when available.
type ValidationError struct {
	Field   string
	BondID  string
	Date    Date
	Problem string
}

func (e *ValidationError) Error() string {
	where := e.Field
	if e.BondID != "" {
		where += fmt.Sprintf(" (issue %q)", e.BondID)
	}
	if e.Date.Valid() {
		where += " " + e.Date.String()
	}
	return where + ": " + e.Problem
}

// Unwrap returns ErrInvalidInput for errors.Is.
func (e *ValidationError) Unwrap() error { return ErrInvalidInput }
