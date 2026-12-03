package view

import "time"

type AccountDetailView struct {
	ID                  string
	CompanyID           string
	UserID              string
	State               string
	CurrencyCode        string
	CreditLimit         string
	OriginalPrincipal   string
	EodBalancePrincipal string
	NextDueDate         *time.Time
	CreatedAt           time.Time
}

type AccountSummaryView struct {
	ID                  string
	CompanyID           string
	State               string
	EodBalancePrincipal string
}
