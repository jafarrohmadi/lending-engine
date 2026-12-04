package service

import (
	"math/rand"
	"testing"

	"github.com/crediq/core/pkg/util/decimal"
)

var defaultOrder = []string{"PENALTY", "FEE", "INTEREST", "PRINCIPAL"}

func due(p, i, f, pen string) DueAmounts {
	return DueAmounts{Principal: m(p), Interest: m(i), Fee: m(f), Penalty: m(pen)}
}

func TestAllocateComponents_FullPayment(t *testing.T) {
	got := AllocateComponents(m("1000"), due("900", "80", "10", "10"), defaultOrder)
	eq(t, "Penalty", got.Penalty, "10")
	eq(t, "Fee", got.Fee, "10")
	eq(t, "Interest", got.Interest, "80")
	eq(t, "Principal", got.Principal, "900")
	eq(t, "Remaining", got.Remaining, "0")
	eq(t, "Total", got.Total(), "1000")
}

func TestAllocateComponents_PartialPayment(t *testing.T) {
	got := AllocateComponents(m("20"), due("900", "80", "10", "10"), defaultOrder)
	eq(t, "Penalty", got.Penalty, "10")
	eq(t, "Fee", got.Fee, "10")
	eq(t, "Interest", got.Interest, "0")
	eq(t, "Principal", got.Principal, "0")
	eq(t, "Remaining", got.Remaining, "0")
}

func TestAllocateComponents_Overpayment(t *testing.T) {
	got := AllocateComponents(m("700"), due("500", "50", "0", "0"), defaultOrder)
	eq(t, "Principal", got.Principal, "500")
	eq(t, "Interest", got.Interest, "50")
	eq(t, "Remaining", got.Remaining, "150")
}

func TestAllocateComponents_CustomOrder_PrincipalFirst(t *testing.T) {
	got := AllocateComponents(m("100"), due("900", "80", "10", "10"), []string{"PRINCIPAL", "INTEREST", "FEE", "PENALTY"})
	eq(t, "Principal", got.Principal, "100")
	eq(t, "others", got.Interest.Add(got.Fee).Add(got.Penalty), "0")
	eq(t, "Remaining", got.Remaining, "0")
}

func TestAllocateComponents_ZeroDue_Skipped(t *testing.T) {
	got := AllocateComponents(m("200"), due("500", "0", "0", "0"), defaultOrder)
	eq(t, "others", got.Interest.Add(got.Fee).Add(got.Penalty), "0")
	eq(t, "Principal", got.Principal, "200")
}

func TestAllocateComponents_ZeroAvailable(t *testing.T) {
	got := AllocateComponents(m("0"), due("500", "50", "10", "10"), defaultOrder)
	eq(t, "Total", got.Total(), "0")
	eq(t, "Remaining", got.Remaining, "0")
}

// Property (decimal-migration 3.4): the allocated parts plus the remainder equal the payment
// exactly, no part exceeds its due, and nothing is negative.
func TestAllocateComponents_Property(t *testing.T) {
	r := rand.New(rand.NewSource(20261204))
	amt := func(max int64) decimal.Money { return decimal.FromInt(r.Int63n(max)).Div(decimal.FromInt(10000)) }
	for i := 0; i < 5000; i++ {
		d := DueAmounts{Principal: amt(1e10), Interest: amt(1e8), Fee: amt(1e6), Penalty: amt(1e6)}
		pay := amt(2e10)
		got := AllocateComponents(pay, d, defaultOrder)
		if !got.Total().Add(got.Remaining).Equal(pay) {
			t.Fatalf("parts %s + remaining %s != payment %s", got.Total(), got.Remaining, pay)
		}
		for name, pair := range map[string][2]decimal.Money{
			"principal": {got.Principal, d.Principal}, "interest": {got.Interest, d.Interest},
			"fee": {got.Fee, d.Fee}, "penalty": {got.Penalty, d.Penalty},
		} {
			if pair[0].IsNegative() || pair[0].GreaterThan(pair[1]) {
				t.Fatalf("%s allocated %s of due %s", name, pair[0], pair[1])
			}
		}
		if got.Remaining.IsNegative() {
			t.Fatalf("negative remainder %s", got.Remaining)
		}
	}
}

func TestParseAllocationOrder_Default(t *testing.T) {
	order := ParseAllocationOrder("")
	if len(order) != 4 || order[0] != "PENALTY" || order[3] != "PRINCIPAL" {
		t.Errorf("unexpected default order: %v", order)
	}
}

func TestParseAllocationOrder_Custom(t *testing.T) {
	order := ParseAllocationOrder("PRINCIPAL,INTEREST,FEE,PENALTY")
	if order[0] != "PRINCIPAL" || order[3] != "PENALTY" {
		t.Errorf("unexpected order: %v", order)
	}
}
