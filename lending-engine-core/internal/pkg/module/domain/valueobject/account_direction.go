package valueobject

type AccountDirection string

const (
	AccountDirectionLending AccountDirection = "LENDING"
	AccountDirectionDeposit AccountDirection = "DEPOSIT"
)

var AccountDirections = []AccountDirection{
	AccountDirectionLending,
	AccountDirectionDeposit,
}

func (v AccountDirection) Valid() bool {
	for _, value := range AccountDirections {
		if v == value {
			return true
		}
	}
	return false
}

func (v AccountDirection) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
