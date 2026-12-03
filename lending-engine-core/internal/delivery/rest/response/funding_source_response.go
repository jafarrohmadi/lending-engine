package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
)

type FundingSourceResponse struct {
	ID                 string    `json:"id"`
	CompanyID          string    `json:"company_id"`
	Name               string    `json:"name"`
	Type               string    `json:"type"`
	CurrencyCode       string    `json:"currency_code"`
	TotalFacilityLimit string    `json:"total_facility_limit"`
	UtilizedFacility   string    `json:"utilized_facility"`
	CreatedAt          time.Time `json:"created_at"`
}

func BuildFundingSourceResponse(s *aggregate.FundingSource) *FundingSourceResponse {
	return &FundingSourceResponse{
		ID:                 s.ID,
		CompanyID:          s.CompanyID,
		Name:               s.Name,
		Type:               string(s.Type),
		CurrencyCode:       s.CurrencyCode,
		TotalFacilityLimit: s.TotalFacilityLimit,
		UtilizedFacility:   s.UtilizedFacility,
		CreatedAt:          s.CreatedAt,
	}
}
