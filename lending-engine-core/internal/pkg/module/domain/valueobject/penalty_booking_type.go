package valueobject

type PenaltyBookingType string

const (
	PenaltyBookingRevenue PenaltyBookingType = "REVENUE"
	PenaltyBookingCharity PenaltyBookingType = "CHARITY"
)

var PenaltyBookingTypes = []PenaltyBookingType{
	PenaltyBookingRevenue,
	PenaltyBookingCharity,
}

func (v PenaltyBookingType) Valid() bool {
	for _, value := range PenaltyBookingTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v PenaltyBookingType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
