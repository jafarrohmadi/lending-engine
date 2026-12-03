package service

import "math"

// DistributeAmount splits totalAmount across a set of proportional limits,
// distributing proportionally and adjusting the largest share for any
// floating-point rounding residual so that the slices always sum exactly
// to totalAmount.
//
// Returns a zero-filled slice when totalAmount is 0 or limits is empty.
// When all limits are 0, the amount is distributed equally across all slots.
func DistributeAmount(totalAmount float64, limits []float64) []float64 {
	if totalAmount == 0 || len(limits) == 0 {
		return make([]float64, len(limits))
	}

	totalLimit := 0.0
	for _, lim := range limits {
		totalLimit += lim
	}

	// Equal split when no meaningful limits are set
	if totalLimit == 0 {
		shares := make([]float64, len(limits))
		each := RoundDecimal(totalAmount/float64(len(limits)), 4)
		sum := 0.0
		for i := range shares {
			shares[i] = each
			sum += each
		}
		// Assign rounding residual to the first slot
		shares[0] = RoundDecimal(shares[0]+(totalAmount-sum), 4)
		return shares
	}

	shares := make([]float64, len(limits))
	sum := 0.0
	for i, lim := range limits {
		share := RoundDecimal(totalAmount*(lim/totalLimit), 4)
		shares[i] = share
		sum += share
	}

	// Assign rounding residual to the largest-limit slot
	diff := totalAmount - sum
	if diff != 0 {
		adjustIdx := 0
		maxLimit := -1.0
		for i, lim := range limits {
			if lim > maxLimit {
				maxLimit = lim
				adjustIdx = i
			}
		}
		shares[adjustIdx] = RoundDecimal(shares[adjustIdx]+diff, 4)
	}

	return shares
}

// RoundDecimal rounds v to the given number of decimal places using
// standard half-up rounding (math.Round).
func RoundDecimal(v float64, places int) float64 {
	ratio := math.Pow(10, float64(places))
	return math.Round(v*ratio) / ratio
}
