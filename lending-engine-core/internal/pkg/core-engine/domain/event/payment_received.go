package event

import "time"

type PaymentReceived struct {
	PaymentID         string
	AccountID         string
	CompanyID         string
	Amount            string
	Currency          string
	PaymentDate       time.Time
	PaymentMethod     string
	PrincipalApplied  string
	InterestApplied   string
	PenaltyApplied    string
	FeeApplied        string
	AccountStateAfter string
	ExternalReference string
	occurredAt        time.Time
}

func NewPaymentReceived(
	paymentID, accountID, companyID, amount, currency string,
	paymentDate time.Time,
	paymentMethod string,
	principalApplied, interestApplied, penaltyApplied, feeApplied string,
	accountStateAfter string,
	externalReference string,
) *PaymentReceived {
	return &PaymentReceived{
		PaymentID:         paymentID,
		AccountID:         accountID,
		CompanyID:         companyID,
		Amount:            amount,
		Currency:          currency,
		PaymentDate:       paymentDate,
		PaymentMethod:     paymentMethod,
		PrincipalApplied:  principalApplied,
		InterestApplied:   interestApplied,
		PenaltyApplied:    penaltyApplied,
		FeeApplied:        feeApplied,
		AccountStateAfter: accountStateAfter,
		ExternalReference: externalReference,
		occurredAt:        time.Now().UTC(),
	}
}

func (e *PaymentReceived) EventType() string {
	return "payment_received"
}

func (e *PaymentReceived) OccurredAt() time.Time {
	return e.occurredAt
}
