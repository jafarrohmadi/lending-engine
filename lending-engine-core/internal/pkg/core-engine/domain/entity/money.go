package entity

import "github.com/crediq/core/pkg/util/decimal"

// shift adds delta to a stored money field (4 decimals, exact).
func shift(field *string, delta decimal.Money) {
	*field = decimal.Format(decimal.ParseOrZero(*field).Add(delta))
}

// paidTolerance is the residue at or below which a bill counts as settled. With exact decimal math
// allocations clear to 0; the tolerance keeps rows written by the old float code (which could
// leave 0.0001) from staying open forever.
var paidTolerance = decimal.MustParse("0.0001")

func dueTotal(principal, interest, fee, penalty string) decimal.Money {
	return decimal.Sum(decimal.ParseOrZero(principal), decimal.ParseOrZero(interest), decimal.ParseOrZero(fee), decimal.ParseOrZero(penalty))
}
