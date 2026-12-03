package repository

type OutboxStatus string

const (
	OutboxStatusPending    OutboxStatus = "PENDING"
	OutboxStatusProcessing OutboxStatus = "PROCESSING"
	OutboxStatusProcessed  OutboxStatus = "PROCESSED"
	OutboxStatusFailed     OutboxStatus = "FAILED"
)

type AggregateType string

const (
	AggregateTypeAccount     AggregateType = "ACCOUNT"
	AggregateTypeTransaction AggregateType = "TRANSACTION"
	AggregateTypePayment     AggregateType = "PAYMENT"
)

var OutboxStatuss = []OutboxStatus{
	OutboxStatusPending,
	OutboxStatusProcessing,
	OutboxStatusProcessed,
	OutboxStatusFailed,
}

func (v OutboxStatus) Valid() bool {
	for _, value := range OutboxStatuss {
		if v == value {
			return true
		}
	}
	return false
}

func (v OutboxStatus) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}

var AggregateTypes = []AggregateType{
	AggregateTypeAccount,
	AggregateTypeTransaction,
	AggregateTypePayment,
}

func (v AggregateType) Valid() bool {
	for _, value := range AggregateTypes {
		if v == value {
			return true
		}
	}
	return false
}

func (v AggregateType) String() *string {
	if v != "" {
		data := string(v)
		return &data
	}
	return nil
}
