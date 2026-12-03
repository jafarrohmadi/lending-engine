package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
)

type AccountResponse struct {
	ID                  string     `json:"id"`
	CompanyID           string     `json:"company_id"`
	UserID              string     `json:"user_id"`
	State               string     `json:"state"`
	CurrencyCode        string     `json:"currency_code"`
	CreditLimit         string     `json:"credit_limit"`
	OriginalPrincipal   string     `json:"original_principal"`
	EodBalancePrincipal string     `json:"eod_balance_principal"`
	NextDueDate         *time.Time `json:"next_due_date,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

func BuildAccountResponse(a *aggregate.CreditAccount) *AccountResponse {
	return &AccountResponse{
		ID:                  a.ID,
		CompanyID:           a.CompanyID,
		UserID:              a.UserID,
		State:               string(a.State),
		CurrencyCode:        a.CurrencyCode,
		CreditLimit:         a.CreditLimit,
		EodBalancePrincipal: a.EodBalancePrincipal,
		NextDueDate:         a.NextDueDate,
		CreatedAt:           a.CreatedAt,
	}
}
