package service

import (
	"testing"
)

func TestCapPolicyConfig_Disabled(t *testing.T) {
	cap := NewCapPolicyConfig(false, "10000", "0.50", "0", "0", "0", "0")

	if cap.IsCapped() {
		t.Error("expected IsCapped=false when cap is disabled")
	}
	if cap.CapHeadroom() != 999_999_999.0 {
		t.Errorf("expected unlimited headroom when disabled, got %f", cap.CapHeadroom())
	}
	got := cap.ApplyCap(5000)
	if got != 5000 {
		t.Errorf("ApplyCap should be identity when disabled, got %f", got)
	}
}

func TestCapPolicyConfig_NotYetCapped(t *testing.T) {
	// original_principal=10000, cap=50% → capAmount=5000
	// already accrued: paidInterest=1000, dueInterest=500 → alreadyAccrued=1500
	cap := NewCapPolicyConfig(true, "10000", "0.50", "1000", "500", "0", "0")

	if cap.IsCapped() {
		t.Error("expected IsCapped=false when headroom remains")
	}
	if cap.CapHeadroom() != 3500 {
		t.Errorf("expected headroom=3500, got %f", cap.CapHeadroom())
	}

	// Accrual of 2000 fits within headroom
	got := cap.ApplyCap(2000)
	if got != 2000 {
		t.Errorf("expected ApplyCap(2000)=2000, got %f", got)
	}

	// Accrual of 4000 exceeds headroom of 3500 → capped at 3500
	got = cap.ApplyCap(4000)
	if got != 3500 {
		t.Errorf("expected ApplyCap(4000)=3500 (capped), got %f", got)
	}
}

func TestCapPolicyConfig_ExactlyAtCap(t *testing.T) {
	// alreadyAccrued = capAmount exactly → should be capped
	cap := NewCapPolicyConfig(true, "10000", "0.50", "2500", "2500", "0", "0")

	if !cap.IsCapped() {
		t.Error("expected IsCapped=true when alreadyAccrued == capAmount")
	}
	if cap.CapHeadroom() != 0 {
		t.Errorf("expected headroom=0, got %f", cap.CapHeadroom())
	}
	got := cap.ApplyCap(100)
	if got != 0 {
		t.Errorf("expected ApplyCap(100)=0 when at cap, got %f", got)
	}
}

func TestCapPolicyConfig_OverCap(t *testing.T) {
	// alreadyAccrued > capAmount (should not happen normally, but must not panic)
	cap := NewCapPolicyConfig(true, "10000", "0.50", "3000", "2500", "0", "0")

	if !cap.IsCapped() {
		t.Error("expected IsCapped=true when alreadyAccrued exceeds capAmount")
	}
	if cap.CapHeadroom() != 0 {
		t.Errorf("expected headroom=0 (not negative), got %f", cap.CapHeadroom())
	}
}

func TestCapPolicyConfig_AllFourComponents(t *testing.T) {
	// paidInterest=200, dueInterest=300, paidPenalty=100, duePenalty=150 → total=750
	// capAmount = 2000 * 0.5 = 1000 → headroom = 250
	cap := NewCapPolicyConfig(true, "2000", "0.50", "200", "300", "100", "150")

	if cap.IsCapped() {
		t.Error("expected not capped")
	}
	if cap.CapHeadroom() != 250 {
		t.Errorf("expected headroom=250, got %f", cap.CapHeadroom())
	}
	got := cap.ApplyCap(500)
	if got != 250 {
		t.Errorf("expected ApplyCap(500)=250, got %f", got)
	}
}
