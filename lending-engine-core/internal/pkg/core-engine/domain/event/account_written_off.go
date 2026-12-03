package event

import "time"

type AccountWrittenOff struct {
	AccountID           string
	CompanyID           string
	DaysPastDue         int
	PrincipalWrittenOff string
	InterestWrittenOff  string
	PenaltyWrittenOff   string
	WrittenOffAt        time.Time
	occurredAt          time.Time
}

func NewAccountWrittenOff(
	accountID, companyID string,
	daysPastDue int,
	principalWrittenOff, interestWrittenOff, penaltyWrittenOff string,
	writtenOffAt time.Time,
) *AccountWrittenOff {
	return &AccountWrittenOff{
		AccountID:           accountID,
		CompanyID:           companyID,
		DaysPastDue:         daysPastDue,
		PrincipalWrittenOff: principalWrittenOff,
		InterestWrittenOff:  interestWrittenOff,
		PenaltyWrittenOff:   penaltyWrittenOff,
		WrittenOffAt:        writtenOffAt,
		occurredAt:          time.Now().UTC(),
	}
}

func (e *AccountWrittenOff) EventType() string {
	return "account_written_off"
}

func (e *AccountWrittenOff) OccurredAt() time.Time {
	return e.occurredAt
}
