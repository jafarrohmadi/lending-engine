package view

import "time"

type FundingSourceView struct {
	ID                 string
	CompanyID          string
	Name               string
	Type               string
	CurrencyCode       string
	TotalFacilityLimit string
	UtilizedFacility   string
	CreatedAt          time.Time
}
