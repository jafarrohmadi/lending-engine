package aggregate

import (
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// CanWriteOffAutomatic checks if an account qualifies for automatic write-off.
func CanWriteOffAutomatic(state valueobject.AccountState, daysInArrears int, defaultThreshold int) bool {
	return state == valueobject.AccountStateDefault && daysInArrears >= (defaultThreshold+180)
}

// CanWriteOffManual checks if an account can be manually written off.
func CanWriteOffManual(state valueobject.AccountState) error {
	if state != valueobject.AccountStateDefault {
		return fmt.Errorf("only accounts in default can be written off")
	}
	return nil
}

// CanFreeze checks if an account can transition into the Frozen state.
func CanFreeze(state valueobject.AccountState) error {
	if state == valueobject.AccountStateClosed || state == valueobject.AccountStateWriteOff || state == valueobject.AccountStatePending {
		return fmt.Errorf("cannot freeze account in state %s", state)
	}
	if state == valueobject.AccountStateFrozen {
		return fmt.Errorf("account is already frozen")
	}
	return nil
}

// CanUnfreeze checks if an account can transition out of the Frozen state.
func CanUnfreeze(state valueobject.AccountState) error {
	if state != valueobject.AccountStateFrozen {
		return fmt.Errorf("account is not frozen")
	}
	return nil
}

// IsPastArrearsTolerance checks if the account DPD exceeds the arrears tolerance period.
func IsPastArrearsTolerance(daysPastDue int, tolerancePeriod int) bool {
	return daysPastDue > tolerancePeriod
}

// QualifiesForDefault checks if an account qualifies to be marked as defaulted.
func QualifiesForDefault(state valueobject.AccountState, daysPastDue int, defaultThreshold int) bool {
	if state == valueobject.AccountStateClosed || state == valueobject.AccountStatePending || state == valueobject.AccountStateFrozen {
		return false
	}
	return daysPastDue > defaultThreshold && state != valueobject.AccountStateDefault && state != valueobject.AccountStateWriteOff
}
