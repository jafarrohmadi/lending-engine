package response

import (
	"encoding/json"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
)

type PaymentResponse struct {
	ID                string                 `json:"id"`
	Status            string                 `json:"status"`
	Amount            string                 `json:"amount"`
	CurrencyCode      string                 `json:"currency_code"`
	IdempotencyKey    string                 `json:"idempotency_key"`
	PaymentMethod     string                 `json:"payment_method"`
	PaymentChannel    string                 `json:"payment_channel"`
	ExternalReference string                 `json:"external_reference,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
}

func BuildPaymentResponse(p aggregate.Payment) PaymentResponse {
	var metadata map[string]interface{}
	if len(p.Metadata) > 0 {
		_ = json.Unmarshal(p.Metadata, &metadata)
	}

	return PaymentResponse{
		ID:                p.ID,
		Status:            string(p.Status),
		Amount:            p.Amount,
		CurrencyCode:      p.CurrencyCode,
		IdempotencyKey:    p.IdempotencyKey,
		PaymentMethod:     p.PaymentMethod,
		PaymentChannel:    p.PaymentChannel,
		ExternalReference: p.ExternalReference,
		Metadata:          metadata,
		CreatedAt:         p.CreatedAt,
	}
}

func BuildPaymentListResponse(pp []aggregate.Payment) []PaymentResponse {
	res := make([]PaymentResponse, 0, len(pp))
	for _, p := range pp {
		res = append(res, BuildPaymentResponse(p))
	}
	return res
}
