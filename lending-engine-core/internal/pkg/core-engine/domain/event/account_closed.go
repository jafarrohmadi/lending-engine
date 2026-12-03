package event

import "time"

type AccountClosed struct {
	AccountID            string
	CompanyID            string
	ClosedAt             time.Time
	Reason               string
	TotalPrincipalRepaid string
	TotalInterestPaid    string
	TotalPenaltyPaid     string
	TotalFeesPaid        string
	occurredAt           time.Time
}

func NewAccountClosed(
	accountID, companyID string,
	closedAt time.Time,
	reason string,
	totalPrincipalRepaid, totalInterestPaid, totalPenaltyPaid, totalFeesPaid string,
) *AccountClosed {
	return &AccountClosed{
		AccountID:            accountID,
		CompanyID:            companyID,
		ClosedAt:             closedAt,
		Reason:               reason,
		TotalPrincipalRepaid: totalPrincipalRepaid,
		TotalInterestPaid:    totalInterestPaid,
		TotalPenaltyPaid:     totalPenaltyPaid,
		TotalFeesPaid:        totalFeesPaid,
		occurredAt:           time.Now().UTC(),
	}
}

func (e *AccountClosed) EventType() string {
	return "account_closed"
}

func (e *AccountClosed) OccurredAt() time.Time {
	return e.occurredAt
}
