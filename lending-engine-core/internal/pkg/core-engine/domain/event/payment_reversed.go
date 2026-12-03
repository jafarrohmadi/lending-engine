package event

import "time"

type PaymentReversed struct {
	PaymentID         string
	AccountID         string
	CompanyID         string
	ReversalPaymentID string
	ReversalReference string
	AmountReversed    string
	Currency          string
	ReversalReason    string
	PrincipalReversed string
	InterestReversed  string
	PenaltyReversed   string
	ReversedAt        time.Time
	occurredAt        time.Time
}

func NewPaymentReversed(
	paymentID, accountID, companyID string,
	reversalPaymentID, reversalReference, amountReversed, currency, reversalReason string,
	principalReversed, interestReversed, penaltyReversed string,
	reversedAt time.Time,
) *PaymentReversed {
	return &PaymentReversed{
		PaymentID:         paymentID,
		AccountID:         accountID,
		CompanyID:         companyID,
		ReversalPaymentID: reversalPaymentID,
		ReversalReference: reversalReference,
		AmountReversed:    amountReversed,
		Currency:          currency,
		ReversalReason:    reversalReason,
		PrincipalReversed: principalReversed,
		InterestReversed:  interestReversed,
		PenaltyReversed:   penaltyReversed,
		ReversedAt:        reversedAt,
		occurredAt:        time.Now().UTC(),
	}
}

func (e *PaymentReversed) EventType() string {
	return "payment_reversed"
}

func (e *PaymentReversed) OccurredAt() time.Time {
	return e.occurredAt
}
