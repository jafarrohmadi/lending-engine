package service

import "github.com/crediq/core/pkg/util/decimal"

// DistributeAmount splits totalAmount across funding sources in proportion to their limits. The
// shares have 4 decimals and sum exactly to totalAmount. When every limit is 0 the amount is split
// evenly. Returns zero shares when totalAmount is 0.
func DistributeAmount(totalAmount decimal.Money, limits []decimal.Money) []decimal.Money {
	if totalAmount.IsZero() || len(limits) == 0 {
		shares := make([]decimal.Money, len(limits))
		for i := range shares {
			shares[i] = decimal.Zero()
		}
		return shares
	}
	return decimal.Allocate(totalAmount, limits)
}
