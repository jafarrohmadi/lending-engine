package command

type CreateFundingSourceCommand struct {
	CompanyID          string
	Name               string
	Type               string
	CurrencyCode       string
	TotalFacilityLimit string
}
