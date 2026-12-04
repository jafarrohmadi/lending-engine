// Package decimal is the only way the engine parses, computes, compares and formats money.
//
// Money is an exact decimal (github.com/shopspring/decimal); no float64 is involved. Stored values
// have 4 decimal places, matching DECIMAL(20,4) in Postgres, and are rounded half-up (away from
// zero), the rule chosen by the owner on 2026-12-04. Intermediate results keep more precision and
// are rounded with Round4 when they are stored, allocated or compared with a limit.
package decimal

import (
	"fmt"
	"strings"

	sd "github.com/shopspring/decimal"
)

// Money is an exact decimal amount.
type Money = sd.Decimal

// StoredScale is the number of decimal places money is stored with.
const StoredScale int32 = 4

// DivisionPrecision is the number of decimal places kept by divisions before final rounding.
const DivisionPrecision int32 = 16

// Zero is 0.
func Zero() Money { return sd.Zero }

// FromInt converts an integer.
func FromInt(i int64) Money { return sd.NewFromInt(i) }

// Parse reads a decimal string. Empty or invalid input is an error, so a required amount can never
// be read as 0 by accident.
func Parse(s string) (Money, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return sd.Zero, fmt.Errorf("decimal: empty amount")
	}
	v, err := sd.NewFromString(t)
	if err != nil {
		return sd.Zero, fmt.Errorf("decimal: invalid amount %q", s)
	}
	return v, nil
}

// ParseOrZero reads a stored amount that may legitimately be empty (an unset column). Invalid
// input also reads as 0; use Parse where the caller must be told.
func ParseOrZero(s string) Money {
	v, err := Parse(s)
	if err != nil {
		return sd.Zero
	}
	return v
}

// MustParse is for constants and tests.
func MustParse(s string) Money {
	v, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

// Round4 rounds half-up to the stored scale.
func Round4(m Money) Money { return m.Round(StoredScale) }

// Format gives the stored form: 4 decimals, rounded half-up. Negative zero prints as 0.0000.
func Format(m Money) string { return FormatScale(m, StoredScale) }

// FormatScale rounds half-up to places and prints exactly that many decimals.
func FormatScale(m Money, places int32) string {
	r := m.Round(places)
	if r.IsZero() {
		r = sd.Zero
	}
	return r.StringFixed(places)
}

// FormatForCurrency rounds for display: IDR without decimals (owner decision), other currencies
// with 2.
func FormatForCurrency(m Money, currency string) string {
	return FormatScale(m, DisplayScale(currency))
}

// DisplayScale is the number of decimals shown for a currency.
func DisplayScale(currency string) int32 {
	switch strings.ToUpper(currency) {
	case "IDR", "JPY", "KRW", "VND":
		return 0
	default:
		return 2
	}
}

// Div divides keeping DivisionPrecision decimals. Division by zero returns 0.
func Div(a, b Money) Money {
	if b.IsZero() {
		return sd.Zero
	}
	return a.DivRound(b, DivisionPrecision)
}

// Min returns the smaller value.
func Min(a, b Money) Money {
	if a.LessThan(b) {
		return a
	}
	return b
}

// Max returns the larger value.
func Max(a, b Money) Money {
	if a.GreaterThan(b) {
		return a
	}
	return b
}

// NonNegative returns m, or 0 when m is negative.
func NonNegative(m Money) Money { return Max(m, sd.Zero) }

// Sum adds the values.
func Sum(values ...Money) Money {
	total := sd.Zero
	for _, v := range values {
		total = total.Add(v)
	}
	return total
}

// Allocate splits total in proportion to weights. Every part has 4 decimals and the parts sum
// exactly to the rounded total: the last part with a positive weight takes the rounding remainder.
// With no positive weight the total is split evenly.
func Allocate(total Money, weights []Money) []Money {
	parts := make([]Money, len(weights))
	if len(weights) == 0 {
		return parts
	}
	total = Round4(total)
	weightSum := sd.Zero
	last := -1
	for i, w := range weights {
		if w.IsPositive() {
			weightSum = weightSum.Add(w)
			last = i
		}
	}
	if last < 0 {
		return SplitEvenly(total, len(weights))
	}
	allocated := sd.Zero
	for i, w := range weights {
		parts[i] = sd.Zero
		if !w.IsPositive() || i == last {
			continue
		}
		parts[i] = total.Mul(w).DivRound(weightSum, DivisionPrecision).RoundDown(StoredScale)
		allocated = allocated.Add(parts[i])
	}
	parts[last] = total.Sub(allocated)
	return parts
}

// SplitEvenly splits total into n parts of 4 decimals; the last part takes the remainder, so the
// parts sum exactly to the rounded total.
func SplitEvenly(total Money, n int) []Money {
	if n <= 0 {
		return nil
	}
	total = Round4(total)
	each := total.DivRound(sd.NewFromInt(int64(n)), DivisionPrecision).RoundDown(StoredScale)
	if total.IsNegative() {
		each = total.DivRound(sd.NewFromInt(int64(n)), DivisionPrecision).RoundUp(StoredScale)
	}
	parts := make([]Money, n)
	for i := range parts {
		parts[i] = each
	}
	parts[n-1] = total.Sub(each.Mul(sd.NewFromInt(int64(n - 1))))
	return parts
}

// FromFloat converts a float that is not money (a rate typed by a client, a statistic) at the
// boundary. Money must never pass through float64.
func FromFloat(f float64) Money { return sd.NewFromFloat(f) }
