package service

import (
	"github.com/crediq/core/pkg/util/decimal"
)

// CapPolicyConfig holds the parameters needed to evaluate the OJK interest/penalty cap: interest
// and penalty together may not exceed CapPercentage x OriginalPrincipal.
type CapPolicyConfig struct {
	Enabled           bool
	OriginalPrincipal decimal.Money
	CapPercentage     decimal.Money
	AlreadyAccrued    decimal.Money // paid interest + due interest + paid penalty + due penalty
}

// unlimitedHeadroom stands for "no cap". It used to be 999,999,999, which silently capped
// penalties above about one billion on large loans when the cap was off.
var unlimitedHeadroom = decimal.MustParse("1000000000000000000")

// NewCapPolicyConfig builds a CapPolicyConfig from the account's current state.
func NewCapPolicyConfig(
	enabled bool,
	originalPrincipal, capPercentage string,
	paidInterest, dueInterest, paidPenalty, duePenalty string,
) CapPolicyConfig {
	if !enabled {
		return CapPolicyConfig{Enabled: false}
	}
	return CapPolicyConfig{
		Enabled:           true,
		OriginalPrincipal: decimal.ParseOrZero(originalPrincipal),
		CapPercentage:     decimal.ParseOrZero(capPercentage),
		AlreadyAccrued: decimal.Sum(
			decimal.ParseOrZero(paidInterest), decimal.ParseOrZero(dueInterest),
			decimal.ParseOrZero(paidPenalty), decimal.ParseOrZero(duePenalty),
		),
	}
}

func (p CapPolicyConfig) capAmount() decimal.Money {
	return decimal.Round4(p.OriginalPrincipal.Mul(p.CapPercentage))
}

// CapHeadroom is what can still be accrued before the cap is reached (never negative). With the
// cap disabled it is effectively unlimited, so callers can use one code path.
func (p CapPolicyConfig) CapHeadroom() decimal.Money {
	if !p.Enabled {
		return unlimitedHeadroom
	}
	return decimal.NonNegative(p.capAmount().Sub(p.AlreadyAccrued))
}

// IsCapped reports whether the cap has already been fully consumed.
func (p CapPolicyConfig) IsCapped() bool {
	if !p.Enabled {
		return false
	}
	return p.AlreadyAccrued.GreaterThanOrEqual(p.capAmount())
}

// ApplyCap returns the part of accrued that the cap still allows.
func (p CapPolicyConfig) ApplyCap(accrued decimal.Money) decimal.Money {
	return decimal.Min(accrued, p.CapHeadroom())
}
