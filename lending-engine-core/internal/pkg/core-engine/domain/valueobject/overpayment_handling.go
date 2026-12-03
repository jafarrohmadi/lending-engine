package valueobject

type OverpaymentHandling string

const (
	OverpaymentAdvancePayment     OverpaymentHandling = "ADVANCE_PAYMENT"
	OverpaymentPrincipalReduction OverpaymentHandling = "PRINCIPAL_REDUCTION"
)
