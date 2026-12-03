package valueobject

type AccountState string

const (
	AccountStatePending   AccountState = "PENDING"
	AccountStateActive    AccountState = "ACTIVE"
	AccountStateInArrears AccountState = "IN_ARREARS" // At least one schedule/statement past due. Accruals continue.
	AccountStateDefault   AccountState = "DEFAULT"    // DPD > default_dpd_threshold. Accruals frozen.
	AccountStateFrozen    AccountState = "FROZEN"     // All operations halted. ALL accruals (interest + penalty) paused.
	AccountStateWriteOff  AccountState = "WRITE_OFF"  // Debt unrecoverable. Written off balance sheet.
	AccountStateClosed    AccountState = "CLOSED"     // Terminal state.
)

var AccountStates = []AccountState{
	AccountStatePending,
	AccountStateActive,
	AccountStateInArrears,
	AccountStateDefault,
	AccountStateFrozen,
	AccountStateWriteOff,
	AccountStateClosed,
}

func (v AccountState) Valid() bool {
	for _, value := range AccountStates {
		if v == value {
			return true
		}
	}
	return false
}

func (v AccountState) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
