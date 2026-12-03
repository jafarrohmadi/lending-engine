package event

import "time"

type AccountInArrears struct {
	AccountID          string
	CompanyID          string
	DaysPastDue        int
	DueDate            time.Time
	OutstandingBalance string
	occurredAt         time.Time
}

func NewAccountInArrears(
	accountID, companyID string,
	daysPastDue int,
	dueDate time.Time,
	outstandingBalance string,
) *AccountInArrears {
	return &AccountInArrears{
		AccountID:          accountID,
		CompanyID:          companyID,
		DaysPastDue:        daysPastDue,
		DueDate:            dueDate,
		OutstandingBalance: outstandingBalance,
		occurredAt:         time.Now().UTC(),
	}
}

func (e *AccountInArrears) EventType() string {
	return "account_in_arrears"
}

func (e *AccountInArrears) OccurredAt() time.Time {
	return e.occurredAt
}
