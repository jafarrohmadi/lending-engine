package valueobject

type ScheduleState string

const (
	ScheduleStatePending      ScheduleState = "PENDING"
	ScheduleStateLate         ScheduleState = "LATE"
	ScheduleStatePaid         ScheduleState = "PAID"
	ScheduleStateRestructured ScheduleState = "RESTRUCTURED"
	// ScheduleStateWrittenOff marks an installment whose unpaid amounts were written off.
	ScheduleStateWrittenOff ScheduleState = "WRITTEN_OFF"
)

var ScheduleStates = []ScheduleState{
	ScheduleStatePending,
	ScheduleStateLate,
	ScheduleStatePaid,
	ScheduleStateRestructured,
	ScheduleStateWrittenOff,
}

func (v ScheduleState) Valid() bool {
	for _, value := range ScheduleStates {
		if v == value {
			return true
		}
	}
	return false
}

func (v ScheduleState) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
