package event

import "time"

type AccountDefaulted struct {
	AccountID            string
	CompanyID            string
	DaysPastDue          int
	DefaultDPDThreshold  int
	OutstandingPrincipal string
	OutstandingInterest  string
	OutstandingPenalty   string
	DefaultedAt          time.Time
	occurredAt           time.Time
}

func NewAccountDefaulted(
	accountID, companyID string,
	daysPastDue int,
	defaultDPDThreshold int,
	outstandingPrincipal, outstandingInterest, outstandingPenalty string,
	defaultedAt time.Time,
) *AccountDefaulted {
	return &AccountDefaulted{
		AccountID:            accountID,
		CompanyID:            companyID,
		DaysPastDue:          daysPastDue,
		DefaultDPDThreshold:  defaultDPDThreshold,
		OutstandingPrincipal: outstandingPrincipal,
		OutstandingInterest:  outstandingInterest,
		OutstandingPenalty:   outstandingPenalty,
		DefaultedAt:          defaultedAt,
		occurredAt:           time.Now().UTC(),
	}
}

func (e *AccountDefaulted) EventType() string {
	return "account_defaulted"
}

func (e *AccountDefaulted) OccurredAt() time.Time {
	return e.occurredAt
}
