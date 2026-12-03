package aggregate

import (
	"encoding/json"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/oklog/ulid/v2"
	// Payment represents the payments table.
)

type Payment struct {
	ID                string                    `db:"id" json:"id"`
	CompanyID         string                    `db:"company_id" json:"company_id"`
	AccountID         string                    `db:"account_id" json:"account_id"`
	Status            valueobject.PaymentStatus `db:"status" json:"status"`
	Amount            string                    `db:"amount" json:"amount"`
	CurrencyCode      string                    `db:"currency_code" json:"currency_code"`
	IdempotencyKey    string                    `db:"idempotency_key" json:"idempotency_key"`
	PaymentMethod     string                    `db:"payment_method" json:"payment_method"`
	PaymentChannel    string                    `db:"payment_channel" json:"payment_channel"`
	ExternalReference string                    `db:"external_reference" json:"external_reference,omitempty"`
	Metadata          []byte                    `db:"metadata" json:"metadata,omitempty"`
	CreatedAt         time.Time                 `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time                 `db:"updated_at" json:"updated_at"`
}

func (Payment) TableName() string {
	return "payments"
}

func BuildPayment(companyID, accountID, amount, currencyCode, idempotencyKey, method, channel, ref string, metadata map[string]interface{}) *Payment {
	metaBytes, _ := json.Marshal(metadata)
	return &Payment{
		ID:                ulid.Make().String(),
		CompanyID:         companyID,
		AccountID:         accountID,
		Status:            valueobject.PaymentStatusCompleted,
		Amount:            amount,
		CurrencyCode:      currencyCode,
		IdempotencyKey:    idempotencyKey,
		PaymentMethod:     method,
		PaymentChannel:    channel,
		ExternalReference: ref,
		Metadata:          metaBytes,
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}
}
