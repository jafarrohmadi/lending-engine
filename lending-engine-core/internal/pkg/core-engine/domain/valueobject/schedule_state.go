package valueobject

type ScheduleState string

const (
	ScheduleStatePending      ScheduleState = "PENDING"
	ScheduleStateLate         ScheduleState = "LATE"
	ScheduleStatePaid         ScheduleState = "PAID"
	ScheduleStateRestructured ScheduleState = "RESTRUCTURED"
)

var ScheduleStates = []ScheduleState{
	ScheduleStatePending,
	ScheduleStateLate,
	ScheduleStatePaid,
	ScheduleStateRestructured,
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
