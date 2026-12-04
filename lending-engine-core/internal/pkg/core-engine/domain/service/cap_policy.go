package service

import (
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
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

// CapScheduledInterest trims the interest of new installment schedules so their total is at most
// headroom (the OJK cap less what is already accrued). The trim comes off the last installments
// first, so the installments due soonest keep the interest they were computed with. Expected and
// due interest are both set; new schedules have nothing paid yet. Returns the amount trimmed.
func CapScheduledInterest(schedules []entity.InstallmentSchedule, headroom decimal.Money) decimal.Money {
	total := decimal.Zero()
	for _, s := range schedules {
		total = total.Add(decimal.ParseOrZero(s.ExpectedInterestAmt))
	}
	excess := total.Sub(decimal.NonNegative(headroom))
	trimmed := decimal.Zero()
	for i := len(schedules) - 1; i >= 0 && excess.IsPositive(); i-- {
		interest := decimal.ParseOrZero(schedules[i].ExpectedInterestAmt)
		cut := decimal.Min(interest, excess)
		kept := decimal.Format(interest.Sub(cut))
		schedules[i].ExpectedInterestAmt = kept
		schedules[i].DueInterestAmt = kept
		excess = excess.Sub(cut)
		trimmed = trimmed.Add(cut)
	}
	return trimmed
}

// ScheduledInterestCommitment is the interest the borrower owes over the life of an installment
// loan: the scheduled interest of every live installment, plus what was paid on installments that a
// restructure replaced. Written-off installments count what was scheduled, since it was accrued.
func ScheduledInterestCommitment(schedules []entity.InstallmentSchedule) decimal.Money {
	total := decimal.Zero()
	for _, s := range schedules {
		if s.State == valueobject.ScheduleStateRestructured {
			total = total.Add(decimal.ParseOrZero(s.PaidInterestAmt))
			continue
		}
		total = total.Add(decimal.ParseOrZero(s.ExpectedInterestAmt))
	}
	return total
}
