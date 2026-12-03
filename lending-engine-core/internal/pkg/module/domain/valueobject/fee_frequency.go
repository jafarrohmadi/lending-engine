package valueobject

type FeeFrequency string

const (
	FeeFrequencyOneTime        FeeFrequency = "ONE_TIME"
	FeeFrequencyMonthly        FeeFrequency = "MONTHLY"
	FeeFrequencyPerTransaction FeeFrequency = "PER_TRANSACTION"
)

var FeeFrequencys = []FeeFrequency{
	FeeFrequencyOneTime,
	FeeFrequencyMonthly,
	FeeFrequencyPerTransaction,
}

func (v FeeFrequency) Valid() bool {
	for _, value := range FeeFrequencys {
		if v == value {
			return true
		}
	}
	return false
}

func (v FeeFrequency) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
