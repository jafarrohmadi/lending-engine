package event

import "time"

type AccountRestructured struct {
	AccountID              string
	CompanyID              string
	OldTenor               int
	NewTenor               int
	OldRate                string
	NewRate                string
	ReamortizationStrategy string
	OldSchedulesCount      int
	NewSchedulesCount      int
	RestructuredAt         time.Time
	occurredAt             time.Time
}

func NewAccountRestructured(
	accountID, companyID string,
	oldTenor, newTenor int,
	oldRate, newRate string,
	reamortizationStrategy string,
	oldSchedulesCount, newSchedulesCount int,
	restructuredAt time.Time,
) *AccountRestructured {
	return &AccountRestructured{
		AccountID:              accountID,
		CompanyID:              companyID,
		OldTenor:               oldTenor,
		NewTenor:               newTenor,
		OldRate:                oldRate,
		NewRate:                newRate,
		ReamortizationStrategy: reamortizationStrategy,
		OldSchedulesCount:      oldSchedulesCount,
		NewSchedulesCount:      newSchedulesCount,
		RestructuredAt:         restructuredAt,
		occurredAt:             time.Now().UTC(),
	}
}

func (e *AccountRestructured) EventType() string {
	return "account_restructured"
}

func (e *AccountRestructured) OccurredAt() time.Time {
	return e.occurredAt
}
