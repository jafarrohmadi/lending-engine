package valueobject

type AllocationStatus string

const (
	AllocationStatusActive    AllocationStatus = "ACTIVE"
	AllocationStatusCancelled AllocationStatus = "CANCELLED"
)

var AllocationStatuss = []AllocationStatus{
	AllocationStatusActive,
	AllocationStatusCancelled,
}

func (v AllocationStatus) Valid() bool {
	for _, value := range AllocationStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v AllocationStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
