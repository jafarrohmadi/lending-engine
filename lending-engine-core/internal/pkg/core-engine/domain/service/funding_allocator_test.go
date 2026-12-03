package service

import (
	"testing"
)

func TestRoundDecimal(t *testing.T) {
	cases := []struct {
		v      float64
		places int
		want   float64
	}{
		{1.23456, 4, 1.2346},
		{1.23454, 4, 1.2345},
		{0.0, 4, 0.0},
		{100.0, 0, 100.0},
	}
	for _, c := range cases {
		got := RoundDecimal(c.v, c.places)
		if got != c.want {
			t.Errorf("RoundDecimal(%f, %d) = %f, want %f", c.v, c.places, got, c.want)
		}
	}
}

func TestDistributeAmount_EqualLimits(t *testing.T) {
	shares := DistributeAmount(1000, []float64{5000, 5000})
	if shares[0] != 500 || shares[1] != 500 {
		t.Errorf("expected [500 500], got %v", shares)
	}
}

func TestDistributeAmount_ProportionalLimits(t *testing.T) {
	shares := DistributeAmount(1000, []float64{6000, 4000})
	if shares[0] != 600 || shares[1] != 400 {
		t.Errorf("expected [600 400], got %v", shares)
	}
}

func TestDistributeAmount_RoundingResidue(t *testing.T) {
	// 100 / 3 → residual assigned to largest-limit slot (all equal → slot 0)
	shares := DistributeAmount(100, []float64{3000, 3000, 3000})
	sum := shares[0] + shares[1] + shares[2]
	if sum != 100 {
		t.Errorf("shares must sum to 100, got %f (shares=%v)", sum, shares)
	}
}

func TestDistributeAmount_ZeroTotal(t *testing.T) {
	shares := DistributeAmount(0, []float64{5000, 5000})
	if shares[0] != 0 || shares[1] != 0 {
		t.Errorf("expected [0 0] for zero total, got %v", shares)
	}
}

func TestDistributeAmount_ZeroLimits(t *testing.T) {
	// All-zero limits → equal split
	shares := DistributeAmount(100, []float64{0, 0})
	sum := shares[0] + shares[1]
	if sum != 100 {
		t.Errorf("expected sum=100 for zero-limits equal split, got %f", sum)
	}
}

func TestDistributeAmount_EmptyLimits(t *testing.T) {
	shares := DistributeAmount(1000, nil)
	if len(shares) != 0 {
		t.Errorf("expected empty slice for nil limits, got %v", shares)
	}
}
