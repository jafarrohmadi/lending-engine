package service

import (
	"testing"
)

var defaultOrder = []string{"PENALTY", "FEE", "INTEREST", "PRINCIPAL"}

func TestAllocateComponents_FullPayment(t *testing.T) {
	due := DueAmounts{Principal: 900, Interest: 80, Fee: 10, Penalty: 10}
	got := AllocateComponents(1000, due, defaultOrder)

	if got.Penalty != 10 {
		t.Errorf("Penalty: want 10, got %f", got.Penalty)
	}
	if got.Fee != 10 {
		t.Errorf("Fee: want 10, got %f", got.Fee)
	}
	if got.Interest != 80 {
		t.Errorf("Interest: want 80, got %f", got.Interest)
	}
	if got.Principal != 900 {
		t.Errorf("Principal: want 900, got %f", got.Principal)
	}
	if got.Remaining != 0 {
		t.Errorf("Remaining: want 0, got %f", got.Remaining)
	}
	if got.Total() != 1000 {
		t.Errorf("Total: want 1000, got %f", got.Total())
	}
}

func TestAllocateComponents_PartialPayment(t *testing.T) {
	// Only enough cash to cover penalty + fee
	due := DueAmounts{Principal: 900, Interest: 80, Fee: 10, Penalty: 10}
	got := AllocateComponents(20, due, defaultOrder)

	if got.Penalty != 10 {
		t.Errorf("Penalty: want 10, got %f", got.Penalty)
	}
	if got.Fee != 10 {
		t.Errorf("Fee: want 10, got %f", got.Fee)
	}
	if got.Interest != 0 {
		t.Errorf("Interest: want 0 (exhausted), got %f", got.Interest)
	}
	if got.Principal != 0 {
		t.Errorf("Principal: want 0 (exhausted), got %f", got.Principal)
	}
	if got.Remaining != 0 {
		t.Errorf("Remaining: want 0, got %f", got.Remaining)
	}
}

func TestAllocateComponents_Overpayment(t *testing.T) {
	due := DueAmounts{Principal: 500, Interest: 50, Fee: 0, Penalty: 0}
	got := AllocateComponents(700, due, defaultOrder)

	if got.Principal != 500 {
		t.Errorf("Principal: want 500, got %f", got.Principal)
	}
	if got.Interest != 50 {
		t.Errorf("Interest: want 50, got %f", got.Interest)
	}
	if got.Remaining != 150 {
		t.Errorf("Remaining: want 150, got %f", got.Remaining)
	}
}

func TestAllocateComponents_CustomOrder_PrincipalFirst(t *testing.T) {
	order := []string{"PRINCIPAL", "INTEREST", "FEE", "PENALTY"}
	due := DueAmounts{Principal: 900, Interest: 80, Fee: 10, Penalty: 10}
	got := AllocateComponents(100, due, order)

	// With only 100 and PRINCIPAL first → 100 goes to principal
	if got.Principal != 100 {
		t.Errorf("Principal: want 100, got %f", got.Principal)
	}
	if got.Interest != 0 || got.Fee != 0 || got.Penalty != 0 {
		t.Errorf("other components should be 0, got i=%f f=%f p=%f", got.Interest, got.Fee, got.Penalty)
	}
	if got.Remaining != 0 {
		t.Errorf("Remaining: want 0, got %f", got.Remaining)
	}
}

func TestAllocateComponents_ZeroDue_Skipped(t *testing.T) {
	due := DueAmounts{Principal: 500, Interest: 0, Fee: 0, Penalty: 0}
	got := AllocateComponents(200, due, defaultOrder)

	if got.Interest != 0 || got.Fee != 0 || got.Penalty != 0 {
		t.Error("zero-due components should not consume any cash")
	}
	if got.Principal != 200 {
		t.Errorf("Principal: want 200, got %f", got.Principal)
	}
}

func TestAllocateComponents_ZeroAvailable(t *testing.T) {
	due := DueAmounts{Principal: 500, Interest: 50, Fee: 10, Penalty: 10}
	got := AllocateComponents(0, due, defaultOrder)

	if got.Total() != 0 {
		t.Errorf("no cash available → total should be 0, got %f", got.Total())
	}
	if got.Remaining != 0 {
		t.Errorf("Remaining should be 0, got %f", got.Remaining)
	}
}

func TestParseAllocationOrder_Default(t *testing.T) {
	order := ParseAllocationOrder("")
	if len(order) != 4 {
		t.Fatalf("expected 4 components, got %d", len(order))
	}
	if order[0] != "PENALTY" || order[3] != "PRINCIPAL" {
		t.Errorf("unexpected default order: %v", order)
	}
}

func TestParseAllocationOrder_Custom(t *testing.T) {
	order := ParseAllocationOrder("PRINCIPAL,INTEREST,FEE,PENALTY")
	if order[0] != "PRINCIPAL" || order[3] != "PENALTY" {
		t.Errorf("unexpected order: %v", order)
	}
}
