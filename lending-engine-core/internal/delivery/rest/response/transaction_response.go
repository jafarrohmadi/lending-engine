package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
)

type TransactionResponse struct {
	ID              string `json:"id"`
	CompanyID       string `json:"company_id"`
	AccountID       string `json:"account_id"`
	EntryType       string `json:"entry_type"`
	TransactionType string `json:"transaction_type"`
	Amount          string `json:"amount"`
	CurrencyCode    string `json:"currency_code"`
	// CreatedBy is the user whose request created the transaction; null for background jobs.
	CreatedBy *string   `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

func BuildTransactionResponse(txn *entity.CreditTransaction) *TransactionResponse {
	return &TransactionResponse{
		ID:              txn.ID,
		CompanyID:       txn.CompanyID,
		AccountID:       txn.AccountID,
		EntryType:       string(txn.EntryType),
		TransactionType: string(txn.TransactionType),
		Amount:          txn.Amount,
		CurrencyCode:    txn.CurrencyCode,
		CreatedBy:       txn.CreatedBy,
		CreatedAt:       txn.CreatedAt,
	}
}

func BuildTransactionListResponse(txns []entity.CreditTransaction) []TransactionResponse {
	res := make([]TransactionResponse, 0, len(txns))
	for _, txn := range txns {
		res = append(res, *BuildTransactionResponse(&txn))
	}
	return res
}
