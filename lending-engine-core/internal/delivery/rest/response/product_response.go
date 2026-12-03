package response

import "github.com/crediq/core/internal/pkg/module/domain/aggregate"

type ProductResponse struct {
	ID                 string `json:"id"`
	CompanyID          string `json:"company_id"`
	Name               string `json:"name"`
	RepaymentStructure string `json:"repayment_structure"`
	CurrencyCode       string `json:"currency_code"`
	InterestRate       string `json:"interest_rate"`
}

func BuildProductResponse(p *aggregate.CreditProduct) *ProductResponse {
	return &ProductResponse{
		ID:                 p.ID,
		CompanyID:          p.CompanyID,
		Name:               p.Name,
		RepaymentStructure: string(p.RepaymentStructure),
		CurrencyCode:       p.CurrencyCode,
		InterestRate:       p.InterestRate,
	}
}
