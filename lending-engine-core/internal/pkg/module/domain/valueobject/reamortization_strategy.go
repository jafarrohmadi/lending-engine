package valueobject

type ReamortizationStrategy string

const (
	ReamortizationProportional    ReamortizationStrategy = "PROPORTIONAL"
	ReamortizationLastInstallment ReamortizationStrategy = "LAST_INSTALLMENT"
)

var ReamortizationStrategys = []ReamortizationStrategy{
	ReamortizationProportional,
	ReamortizationLastInstallment,
}

func (v ReamortizationStrategy) Valid() bool {
	for _, value := range ReamortizationStrategys {
		if v == value {
			return true
		}
	}
	return false
}

func (v ReamortizationStrategy) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
