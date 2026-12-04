package event

import "time"

// AccountWrittenOff is raised when an account's outstanding amounts are written off. Principal,
// penalty and fee are what the borrower owed. Interest is the interest the ledger had recognised
// and was not paid; projected interest for periods not yet earned is cleared without a booking.
type AccountWrittenOff struct {
	AccountID           string
	CompanyID           string
	DaysPastDue         int
	PrincipalWrittenOff string
	InterestWrittenOff  string
	PenaltyWrittenOff   string
	FeeWrittenOff       string
	WrittenOffAt        time.Time
	occurredAt          time.Time
}

func NewAccountWrittenOff(
	accountID, companyID string,
	daysPastDue int,
	principalWrittenOff, interestWrittenOff, penaltyWrittenOff, feeWrittenOff string,
	writtenOffAt time.Time,
) *AccountWrittenOff {
	return &AccountWrittenOff{
		AccountID:           accountID,
		CompanyID:           companyID,
		DaysPastDue:         daysPastDue,
		PrincipalWrittenOff: principalWrittenOff,
		InterestWrittenOff:  interestWrittenOff,
		PenaltyWrittenOff:   penaltyWrittenOff,
		FeeWrittenOff:       feeWrittenOff,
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
