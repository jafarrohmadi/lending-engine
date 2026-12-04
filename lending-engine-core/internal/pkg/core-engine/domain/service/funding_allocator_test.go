package service

import (
	"math/rand"
	"testing"

	"github.com/crediq/core/pkg/util/decimal"
)

func ms(vals ...string) []decimal.Money {
	out := make([]decimal.Money, len(vals))
	for i, v := range vals {
		out[i] = m(v)
	}
	return out
}

func TestDistributeAmount_EqualLimits(t *testing.T) {
	s := DistributeAmount(m("1000"), ms("5000", "5000"))
	eq(t, "0", s[0], "500")
	eq(t, "1", s[1], "500")
}

func TestDistributeAmount_ProportionalLimits(t *testing.T) {
	s := DistributeAmount(m("1000"), ms("6000", "4000"))
	eq(t, "0", s[0], "600")
	eq(t, "1", s[1], "400")
}

func TestDistributeAmount_RoundingResidue(t *testing.T) {
	s := DistributeAmount(m("100"), ms("3000", "3000", "3000"))
	eq(t, "sum", decimal.Sum(s...), "100")
}

func TestDistributeAmount_ZeroTotal(t *testing.T) {
	s := DistributeAmount(m("0"), ms("5000", "5000"))
	eq(t, "sum", decimal.Sum(s...), "0")
}

func TestDistributeAmount_ZeroLimits(t *testing.T) {
	s := DistributeAmount(m("100"), ms("0", "0"))
	eq(t, "sum", decimal.Sum(s...), "100")
}

func TestDistributeAmount_EmptyLimits(t *testing.T) {
	if s := DistributeAmount(m("1000"), nil); len(s) != 0 {
		t.Errorf("expected empty slice for nil limits, got %v", s)
	}
}

// Property (decimal-migration 3.5): shares sum exactly to the amount and are never negative.
func TestDistributeAmount_Property(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for i := 0; i < 3000; i++ {
		total := decimal.FromInt(r.Int63n(1e12)).Div(decimal.FromInt(10000))
		limits := make([]decimal.Money, 1+r.Intn(6))
		for j := range limits {
			limits[j] = decimal.FromInt(r.Int63n(1e9))
		}
		s := DistributeAmount(total, limits)
		if !decimal.Sum(s...).Equal(decimal.Round4(total)) {
			t.Fatalf("shares %v sum to %s, want %s", s, decimal.Sum(s...), total)
		}
		for _, x := range s {
			if x.IsNegative() {
				t.Fatalf("negative share %s", x)
			}
		}
	}
}
