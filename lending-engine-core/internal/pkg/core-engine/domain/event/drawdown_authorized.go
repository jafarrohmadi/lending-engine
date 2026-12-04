package event

import (
	"time"

	"github.com/crediq/core/pkg/util/decimal"
)

// DrawdownAuthorized is raised when part of a revolving account's limit is reserved for a drawdown.
type DrawdownAuthorized struct {
	DrawdownID string
	AccountID  string
	CompanyID  string
	Amount     decimal.Money
	Currency   string
	occurredAt time.Time
}

func NewDrawdownAuthorized(drawdownID, accountID, companyID string, amount decimal.Money, currency string) *DrawdownAuthorized {
	return &DrawdownAuthorized{
		DrawdownID: drawdownID,
		AccountID:  accountID,
		CompanyID:  companyID,
		Amount:     amount,
		Currency:   currency,
		occurredAt: time.Now().UTC(),
	}
}

func (e *DrawdownAuthorized) EventType() string {
	return "drawdown_authorized"
}

func (e *DrawdownAuthorized) OccurredAt() time.Time {
	return e.occurredAt
}
