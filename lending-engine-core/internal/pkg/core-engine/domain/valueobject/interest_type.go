package valueobject

type InterestType string

const (
	InterestTypeFlat             InterestType = "FLAT"
	InterestTypeDecliningBalance InterestType = "DECLINING_BALANCE"
)

var InterestTypes = []InterestType{
	InterestTypeFlat,
	InterestTypeDecliningBalance,
}

func (v InterestType) Valid() bool {
	for _, value := range InterestTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v InterestType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
