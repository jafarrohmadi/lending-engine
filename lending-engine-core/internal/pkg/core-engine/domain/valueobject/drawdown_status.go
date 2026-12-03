package valueobject

type DrawdownStatus string

const (
	DrawdownStatusPending      DrawdownStatus = "PENDING"
	DrawdownStatusAuthorized   DrawdownStatus = "AUTHORIZED"
	DrawdownStatusSettled      DrawdownStatus = "SETTLED"
	DrawdownStatusCancelled    DrawdownStatus = "CANCELLED"
	DrawdownStatusFailed       DrawdownStatus = "FAILED"
	DrawdownStatusForceSettled DrawdownStatus = "FORCE_SETTLED"
	DrawdownStatusRefunded     DrawdownStatus = "REFUNDED"
)

var DrawdownStatuss = []DrawdownStatus{
	DrawdownStatusPending,
	DrawdownStatusAuthorized,
	DrawdownStatusSettled,
	DrawdownStatusCancelled,
	DrawdownStatusFailed,
	DrawdownStatusForceSettled,
	DrawdownStatusRefunded,
}

func (v DrawdownStatus) Valid() bool {
	for _, value := range DrawdownStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v DrawdownStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
