package repository

type OutboxEventType string

const (
	OutboxEventAccountActivated    OutboxEventType = "ACCOUNT_ACTIVATED"
	OutboxEventPaymentCompleted    OutboxEventType = "PAYMENT_COMPLETED"
	OutboxEventAccountClosed       OutboxEventType = "ACCOUNT_CLOSED"
	OutboxEventStatementIssued     OutboxEventType = "STATEMENT_ISSUED"
	OutboxEventAccountInArrears    OutboxEventType = "ACCOUNT_IN_ARREARS"
	OutboxEventAccountDefault      OutboxEventType = "ACCOUNT_DEFAULT"
	OutboxEventAccountWrittenOff   OutboxEventType = "ACCOUNT_WRITTEN_OFF"
	OutboxEventAccountRestructured OutboxEventType = "ACCOUNT_RESTRUCTURED"
	OutboxEventPaymentReversed     OutboxEventType = "PAYMENT_REVERSED"
	OutboxEventDrawdownSettled     OutboxEventType = "DRAWDOWN_SETTLED"
	OutboxEventDrawdownAuthorized  OutboxEventType = "ACCOUNT_DRAWDOWN_AUTHORIZED"
)

type OutboxAggregateType string

const (
	OutboxAggregateAccount OutboxAggregateType = "ACCOUNT"
	OutboxAggregatePayment OutboxAggregateType = "PAYMENT"
)

type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "PENDING"
	OutboxStatusCompleted OutboxStatus = "COMPLETED"
	OutboxStatusFailed    OutboxStatus = "FAILED"
)
