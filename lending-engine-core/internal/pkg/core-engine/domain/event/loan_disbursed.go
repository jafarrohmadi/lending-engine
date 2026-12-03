package event

import "time"

type LoanDisbursed struct {
	AccountID          string
	CompanyID          string
	CreditProductID    string
	UserID             string
	State              string
	CreditLimit        string
	Currency           string
	RepaymentStructure string
	DisbursedAt        time.Time
	occurredAt         time.Time
}

func NewLoanDisbursed(
	accountID, companyID, productID, userID, state, limit, currency, structure string,
	disbursedAt time.Time,
) *LoanDisbursed {
	return &LoanDisbursed{
		AccountID:          accountID,
		CompanyID:          companyID,
		CreditProductID:    productID,
		UserID:             userID,
		State:              state,
		CreditLimit:        limit,
		Currency:           currency,
		RepaymentStructure: structure,
		DisbursedAt:        disbursedAt,
		occurredAt:         time.Now().UTC(),
	}
}

func (e *LoanDisbursed) EventType() string {
	return "loan_disbursed"
}

func (e *LoanDisbursed) OccurredAt() time.Time {
	return e.occurredAt
}
