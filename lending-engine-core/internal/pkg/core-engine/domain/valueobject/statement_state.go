package valueobject

type StatementState string

const (
	StatementStateUnbilled      StatementState = "UNBILLED"
	StatementStateIssued        StatementState = "ISSUED"
	StatementStatePartiallyPaid StatementState = "PARTIALLY_PAID"
	StatementStatePaid          StatementState = "PAID"
	StatementStateOverdue       StatementState = "OVERDUE"
	// StatementStateWrittenOff marks a statement whose unpaid amounts were written off.
	StatementStateWrittenOff StatementState = "WRITTEN_OFF"
)

var StatementStates = []StatementState{
	StatementStateUnbilled,
	StatementStateIssued,
	StatementStatePartiallyPaid,
	StatementStatePaid,
	StatementStateOverdue,
	StatementStateWrittenOff,
}

func (s StatementState) Valid() bool {
	for _, value := range StatementStates {
		if s == value {
			return true
		}
	}
	return false
}

func (s StatementState) String() *string {
	str := string(s)
	return &str
}
