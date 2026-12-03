package valueobject

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "PENDING"
	PaymentStatusCompleted PaymentStatus = "COMPLETED"
	PaymentStatusFailed    PaymentStatus = "FAILED"
	PaymentStatusReversed  PaymentStatus = "REVERSED"
)

var PaymentStatuss = []PaymentStatus{
	PaymentStatusPending,
	PaymentStatusCompleted,
	PaymentStatusFailed,
	PaymentStatusReversed,
}

func (v PaymentStatus) Valid() bool {
	for _, value := range PaymentStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v PaymentStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
