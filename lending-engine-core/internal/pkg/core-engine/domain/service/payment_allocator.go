package service

import (
	"strings"
)

// DueAmounts holds the outstanding balance for a single billing item
// (an entity.InstallmentSchedule or a entity.BillingStatement) broken down by component.
// All values are plain float64 — callers are responsible for parsing from
// the string fields on the entity before invoking AllocateComponents.
type DueAmounts struct {
	Principal float64
	Interest  float64
	Fee       float64
	Penalty   float64
}

// ComponentAllocation is the result of allocating a payment against a single
// billing item.  Remaining is the un-used portion of the available cash after
// this item's dues have been satisfied.
type ComponentAllocation struct {
	Principal float64
	Interest  float64
	Fee       float64
	Penalty   float64
	Remaining float64
}

// Total returns the sum of all allocated component amounts.
func (a ComponentAllocation) Total() float64 {
	return a.Principal + a.Interest + a.Fee + a.Penalty
}

// AllocateComponents greedily assigns available cash to the components of a
// single billing item according to the specified priority order.
//
// For each component in order:
//   - The allocated amount is min(due, available).
//   - Available is reduced by the allocated amount before moving to the next
//     component.
//
// Unknown component strings are silently skipped.
// The function is pure — it does not mutate any aggregate or entity.
func AllocateComponents(available float64, due DueAmounts, order []string) ComponentAllocation {
	result := ComponentAllocation{Remaining: available}

	for _, comp := range order {
		if result.Remaining <= 0 {
			break
		}
		comp = strings.TrimSpace(comp)

		var dueAmt *float64
		var allocated *float64

		switch comp {
		case "PENALTY":
			dueAmt = &due.Penalty
			allocated = &result.Penalty
		case "FEE":
			dueAmt = &due.Fee
			allocated = &result.Fee
		case "INTEREST":
			dueAmt = &due.Interest
			allocated = &result.Interest
		case "PRINCIPAL":
			dueAmt = &due.Principal
			allocated = &result.Principal
		default:
			continue
		}

		if *dueAmt <= 0 {
			continue
		}

		alloc := *dueAmt
		if result.Remaining < alloc {
			alloc = result.Remaining
		}
		*allocated = alloc
		result.Remaining -= alloc
	}

	return result
}

// ParseAllocationOrder splits the comma-separated RepaymentAllocationOrder
// config string into a cleaned slice.  Returns the default order when the
// input is empty.
func ParseAllocationOrder(orderStr string) []string {
	if orderStr == "" {
		orderStr = "PENALTY,FEE,INTEREST,PRINCIPAL"
	}
	return strings.Split(orderStr, ",")
}
