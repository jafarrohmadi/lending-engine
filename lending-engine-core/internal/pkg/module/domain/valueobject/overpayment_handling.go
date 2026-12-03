package valueobject

type OverpaymentHandling string

const (
	OverpaymentAdvancePayment     OverpaymentHandling = "ADVANCE_PAYMENT"
	OverpaymentPrincipalReduction OverpaymentHandling = "PRINCIPAL_REDUCTION"
)

var OverpaymentHandlings = []OverpaymentHandling{
	OverpaymentAdvancePayment,
	OverpaymentPrincipalReduction,
}

func (v OverpaymentHandling) Valid() bool {
	for _, value := range OverpaymentHandlings {
		if v == value {
			return true
		}
	}
	return false
}

func (v OverpaymentHandling) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
