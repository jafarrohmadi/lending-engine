package valueobject

type FeeType string

const (
	FeeTypeFlat       FeeType = "FLAT"
	FeeTypePercentage FeeType = "PERCENTAGE"
)

var FeeTypes = []FeeType{
	FeeTypeFlat,
	FeeTypePercentage,
}

func (v FeeType) Valid() bool {
	for _, value := range FeeTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v FeeType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
