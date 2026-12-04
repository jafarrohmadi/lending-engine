package event

import (
	"time"

	"github.com/crediq/core/pkg/util/decimal"
)

type DrawdownSettled struct {
	DrawdownID    string
	TransactionID string
	AccountID     string
	CompanyID     string
	Amount        decimal.Money
	Currency      string
	SettledAt     time.Time
	occurredAt    time.Time
}

func NewDrawdownSettled(
	drawdownID, transactionID, accountID, companyID string,
	amount decimal.Money,
	currency string,
	settledAt time.Time,
) *DrawdownSettled {
	return &DrawdownSettled{
		DrawdownID:    drawdownID,
		TransactionID: transactionID,
		AccountID:     accountID,
		CompanyID:     companyID,
		Amount:        amount,
		Currency:      currency,
		SettledAt:     settledAt,
		occurredAt:    time.Now().UTC(),
	}
}

func (e *DrawdownSettled) EventType() string {
	return "drawdown_settled"
}

func (e *DrawdownSettled) OccurredAt() time.Time {
	return e.occurredAt
}
