package valueobject

type RestructureFeeHandling string

const (
	RestructureFeeCapitalize      RestructureFeeHandling = "CAPITALIZE"
	RestructureFeeSeparateBilling RestructureFeeHandling = "SEPARATE_BILLING"
)

var RestructureFeeHandlings = []RestructureFeeHandling{
	RestructureFeeCapitalize,
	RestructureFeeSeparateBilling,
}

func (v RestructureFeeHandling) Valid() bool {
	for _, value := range RestructureFeeHandlings {
		if v == value {
			return true
		}
	}
	return false
}

func (v RestructureFeeHandling) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
