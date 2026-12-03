package service

import (
	"strconv"
)

// CapPolicyConfig holds the parameters needed to evaluate the interest/penalty cap.
// It is constructed from a credit account before calling any accrual method.
type CapPolicyConfig struct {
	Enabled           bool
	OriginalPrincipal float64
	CapPercentage     float64
	AlreadyAccrued    float64 // sum of paidInterest + dueInterest + paidPenalty + duePenalty
}

// NewCapPolicyConfig builds a CapPolicyConfig from the account's current state.
// Call this once at the start of an accrual method instead of repeating the same
// strconv.ParseFloat calls four separate times.
func NewCapPolicyConfig(
	enabled bool,
	originalPrincipal, capPercentage string,
	paidInterest, dueInterest, paidPenalty, duePenalty string,
) CapPolicyConfig {
	if !enabled {
		return CapPolicyConfig{Enabled: false}
	}

	origPrincipal := parseDecimalCap(originalPrincipal)
	capPct := parseDecimalCap(capPercentage)
	alreadyAccrued := parseDecimalCap(paidInterest) +
		parseDecimalCap(dueInterest) +
		parseDecimalCap(paidPenalty) +
		parseDecimalCap(duePenalty)

	return CapPolicyConfig{
		Enabled:           true,
		OriginalPrincipal: origPrincipal,
		CapPercentage:     capPct,
		AlreadyAccrued:    alreadyAccrued,
	}
}

// CapHeadroom returns the remaining amount that can still be accrued before the cap
// is breached. Returns a very large number (effectively unlimited) when the cap is
// disabled so callers can use a single code path.
func (p CapPolicyConfig) CapHeadroom() float64 {
	const unlimited = 999_999_999.0
	if !p.Enabled {
		return unlimited
	}
	capAmount := p.OriginalPrincipal * p.CapPercentage
	headroom := capAmount - p.AlreadyAccrued
	if headroom < 0 {
		return 0
	}
	return headroom
}

// IsCapped reports whether the cap has already been fully consumed.
func (p CapPolicyConfig) IsCapped() bool {
	if !p.Enabled {
		return false
	}
	capAmount := p.OriginalPrincipal * p.CapPercentage
	return p.AlreadyAccrued >= capAmount
}

// ApplyCap returns the portion of `accrued` that is still allowed under the cap.
// If the cap is disabled or there is sufficient headroom, the original value is
// returned unchanged.
func (p CapPolicyConfig) ApplyCap(accrued float64) float64 {
	headroom := p.CapHeadroom()
	if accrued > headroom {
		return headroom
	}
	return accrued
}

// parseDecimalCap is a package-local helper that silently returns 0 on parse failure.
func parseDecimalCap(s string) float64 {
	if s == "" {
		return 0
	}
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
