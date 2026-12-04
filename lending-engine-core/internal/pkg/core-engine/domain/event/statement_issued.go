package event

import "time"

// StatementIssued is raised when EOD cuts a billing statement for a statement-based account.
type StatementIssued struct {
	StatementID   string
	AccountID     string
	CompanyID     string
	StatementDate time.Time
	DueDate       time.Time
	occurredAt    time.Time
}

func NewStatementIssued(statementID, accountID, companyID string, statementDate, dueDate time.Time) *StatementIssued {
	return &StatementIssued{
		StatementID:   statementID,
		AccountID:     accountID,
		CompanyID:     companyID,
		StatementDate: statementDate,
		DueDate:       dueDate,
		occurredAt:    time.Now().UTC(),
	}
}

func (e *StatementIssued) EventType() string {
	return "statement_issued"
}

func (e *StatementIssued) OccurredAt() time.Time {
	return e.occurredAt
}
