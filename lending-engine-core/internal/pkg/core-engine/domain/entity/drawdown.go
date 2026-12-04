package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"
)

// Drawdown is a card authorization hold. It is created AUTHORIZED, reserves part of the
// account's available limit, and is closed by exactly one settlement.
type Drawdown struct {
	ID            string                     `db:"id" json:"id"`
	CompanyID     string                     `db:"company_id" json:"company_id"`
	AccountID     string                     `db:"account_id" json:"account_id"`
	Amount        string                     `db:"amount" json:"amount"`
	SettledAmount *string                    `db:"settled_amount" json:"settled_amount,omitempty"`
	Status        valueobject.DrawdownStatus `db:"status" json:"status"`
	TransactionID *string                    `db:"transaction_id" json:"transaction_id,omitempty"`
	CreatedAt     time.Time                  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time                  `db:"updated_at" json:"updated_at"`
	SettledAt     *time.Time                 `db:"settled_at" json:"settled_at,omitempty"`
}

func (Drawdown) TableName() string {
	return "credit_drawdowns"
}

func BuildDrawdown(companyID, accountID, amount string) *Drawdown {
	now := time.Now()
	return &Drawdown{
		ID:        ulid.Make().String(),
		CompanyID: companyID,
		AccountID: accountID,
		Amount:    amount,
		Status:    valueobject.DrawdownStatusAuthorized,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
