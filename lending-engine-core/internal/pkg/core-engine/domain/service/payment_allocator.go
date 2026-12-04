package service

import (
	"strings"

	"github.com/crediq/core/pkg/util/decimal"
)

// DueAmounts holds the outstanding balance of one billing item (an installment schedule or a
// billing statement) by component.
type DueAmounts struct {
	Principal decimal.Money
	Interest  decimal.Money
	Fee       decimal.Money
	Penalty   decimal.Money
}

// ComponentAllocation is the result of allocating a payment against one billing item. Remaining
// is the part of the available cash not used by this item.
type ComponentAllocation struct {
	Principal decimal.Money
	Interest  decimal.Money
	Fee       decimal.Money
	Penalty   decimal.Money
	Remaining decimal.Money
}

// Total returns the sum of the allocated components.
func (a ComponentAllocation) Total() decimal.Money {
	return decimal.Sum(a.Principal, a.Interest, a.Fee, a.Penalty)
}

// AllocateComponents assigns available cash to the components of one billing item in the given
// priority order: each component gets min(due, available). The parts plus Remaining always equal
// available exactly. Unknown component names are skipped. The function is pure.
func AllocateComponents(available decimal.Money, due DueAmounts, order []string) ComponentAllocation {
	result := ComponentAllocation{
		Principal: decimal.Zero(), Interest: decimal.Zero(), Fee: decimal.Zero(), Penalty: decimal.Zero(),
		Remaining: available,
	}

	for _, comp := range order {
		if !result.Remaining.IsPositive() {
			break
		}
		var dueAmt decimal.Money
		var allocated *decimal.Money
		switch strings.TrimSpace(comp) {
		case "PENALTY":
			dueAmt, allocated = due.Penalty, &result.Penalty
		case "FEE":
			dueAmt, allocated = due.Fee, &result.Fee
		case "INTEREST":
			dueAmt, allocated = due.Interest, &result.Interest
		case "PRINCIPAL":
			dueAmt, allocated = due.Principal, &result.Principal
		default:
			continue
		}
		if !dueAmt.IsPositive() {
			continue
		}
		alloc := decimal.Min(dueAmt, result.Remaining)
		*allocated = alloc
		result.Remaining = result.Remaining.Sub(alloc)
	}

	return result
}

// ParseAllocationOrder splits the comma-separated RepaymentAllocationOrder config string into a
// cleaned slice. Returns the default order when the input is empty.
func ParseAllocationOrder(orderStr string) []string {
	if orderStr == "" {
		orderStr = "PENALTY,FEE,INTEREST,PRINCIPAL"
	}
	return strings.Split(orderStr, ",")
}
