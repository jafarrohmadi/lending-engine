// Package validation holds small input checks shared by the contexts, with one error type the HTTP
// layer maps to 422.
package validation

import (
	"errors"
	"fmt"

	"github.com/crediq/core/pkg/util/decimal"
)

// ErrInvalid marks input that is well formed JSON but not acceptable.
var ErrInvalid = errors.New("lending-engine-core: invalid input")

// Fraction checks that a decimal string lies in (0, max] or [0, max] when zeroOK is true. Rates
// and percentages in this engine are fractions (0.12 is 12%), so a value such as "12" or "100" is
// almost always a percentage typed into a fraction field.
func Fraction(field, value string, max int64, zeroOK bool) error {
	if value == "" {
		return nil // unset fields are defaulted by the caller
	}
	f, err := decimal.Parse(value)
	if err != nil {
		return fmt.Errorf("%w: %s %q is not a number", ErrInvalid, field, value)
	}
	if f.IsNegative() || (!zeroOK && f.IsZero()) || f.GreaterThan(decimal.FromInt(max)) {
		bound := "(0"
		if zeroOK {
			bound = "[0"
		}
		return fmt.Errorf("%w: %s %q must be a fraction in %s, %d] (0.12 means 12%%)", ErrInvalid, field, value, bound, max)
	}
	return nil
}
