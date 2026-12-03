package request

type CreateFundingSourceRequest struct {
	CompanyID          string `json:"-"`
	Name               string `json:"name" validate:"required"`
	Type               string `json:"type" validate:"required"`
	CurrencyCode       string `json:"currency_code" validate:"required,len=3"`
	TotalFacilityLimit string `json:"total_facility_limit" validate:"required"`
}
