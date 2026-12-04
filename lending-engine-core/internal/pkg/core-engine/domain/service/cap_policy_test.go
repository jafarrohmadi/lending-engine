package service

import (
	"testing"

	"github.com/crediq/core/pkg/util/decimal"
)

func m(s string) decimal.Money { return decimal.MustParse(s) }

func eq(t *testing.T, name string, got decimal.Money, want string) {
	t.Helper()
	if !got.Equal(m(want)) {
		t.Errorf("%s: got %s, want %s", name, got, want)
	}
}

func TestCapPolicyConfig_Disabled(t *testing.T) {
	cap := NewCapPolicyConfig(false, "10000", "0.50", "0", "0", "0", "0")
	if cap.IsCapped() {
		t.Error("expected IsCapped=false when cap is disabled")
	}
	// Large amounts must not be cut when the cap is off (the old "unlimited" was 999,999,999).
	eq(t, "ApplyCap", cap.ApplyCap(m("5000000000")), "5000000000")
}

func TestCapPolicyConfig_NotYetCapped(t *testing.T) {
	// capAmount = 10000 x 0.5 = 5000; already accrued 1500 -> headroom 3500
	cap := NewCapPolicyConfig(true, "10000", "0.50", "1000", "500", "0", "0")
	if cap.IsCapped() {
		t.Error("expected IsCapped=false when headroom remains")
	}
	eq(t, "headroom", cap.CapHeadroom(), "3500")
	eq(t, "fits", cap.ApplyCap(m("2000")), "2000")
	eq(t, "capped", cap.ApplyCap(m("4000")), "3500")
}

func TestCapPolicyConfig_ExactlyAtCap(t *testing.T) {
	cap := NewCapPolicyConfig(true, "10000", "0.50", "2500", "2500", "0", "0")
	if !cap.IsCapped() {
		t.Error("expected IsCapped=true when alreadyAccrued == capAmount")
	}
	eq(t, "headroom", cap.CapHeadroom(), "0")
	eq(t, "ApplyCap", cap.ApplyCap(m("100")), "0")
}

func TestCapPolicyConfig_OverCap(t *testing.T) {
	cap := NewCapPolicyConfig(true, "10000", "0.50", "3000", "2500", "0", "0")
	if !cap.IsCapped() {
		t.Error("expected IsCapped=true when alreadyAccrued exceeds capAmount")
	}
	eq(t, "headroom never negative", cap.CapHeadroom(), "0")
}

func TestCapPolicyConfig_AllFourComponents(t *testing.T) {
	cap := NewCapPolicyConfig(true, "2000", "0.50", "200", "300", "100", "150")
	if cap.IsCapped() {
		t.Error("expected not capped")
	}
	eq(t, "headroom", cap.CapHeadroom(), "250")
	eq(t, "ApplyCap", cap.ApplyCap(m("500")), "250")
}

func TestCapPolicyConfig_ExactDecimals(t *testing.T) {
	// 0.1 + 0.2 style amounts: float math left 0.30000000000000004 of headroom here.
	cap := NewCapPolicyConfig(true, "1", "1.0", "0.1", "0.2", "0.3", "0.4")
	if !cap.IsCapped() {
		t.Fatalf("1.0 accrued against a cap of 1.0 must be capped, headroom %s", cap.CapHeadroom())
	}
}
