package valueobject

type CollectionStatus string

const (
	CollectionStatusOpen       CollectionStatus = "OPEN"
	CollectionStatusInProgress CollectionStatus = "IN_PROGRESS"
	CollectionStatusPromise    CollectionStatus = "PROMISE_TO_PAY"
	CollectionStatusSettled    CollectionStatus = "SETTLED"
	CollectionStatusFailed     CollectionStatus = "FAILED"
)

var CollectionStatuss = []CollectionStatus{
	CollectionStatusOpen,
	CollectionStatusInProgress,
	CollectionStatusPromise,
	CollectionStatusSettled,
	CollectionStatusFailed,
}

func (v CollectionStatus) Valid() bool {
	for _, value := range CollectionStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v CollectionStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
