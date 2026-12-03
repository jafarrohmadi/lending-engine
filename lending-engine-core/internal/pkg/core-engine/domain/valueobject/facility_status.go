package valueobject

type FacilityStatus string

const (
	FacilityStatusActive    FacilityStatus = "ACTIVE"
	FacilityStatusSuspended FacilityStatus = "SUSPENDED"
	FacilityStatusClosed    FacilityStatus = "CLOSED"
)

var FacilityStatuss = []FacilityStatus{
	FacilityStatusActive,
	FacilityStatusSuspended,
	FacilityStatusClosed,
}

func (v FacilityStatus) Valid() bool {
	for _, value := range FacilityStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v FacilityStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
