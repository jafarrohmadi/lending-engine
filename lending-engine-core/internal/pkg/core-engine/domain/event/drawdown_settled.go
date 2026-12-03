package event

import "time"

type DrawdownSettled struct {
	DrawdownID    string
	TransactionID string
	AccountID     string
	CompanyID     string
	Amount        float64
	Currency      string
	SettledAt     time.Time
	occurredAt    time.Time
}

func NewDrawdownSettled(
	drawdownID, transactionID, accountID, companyID string,
	amount float64,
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
