package aggregate

import (
	"errors"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
	"github.com/oklog/ulid/v2"
)

var ErrNoFundingSourceRegistered = errors.New("lending-engine-core:no funding source registered")

type FundingSource struct {
	ID                 string                        `db:"id" json:"id"`
	CompanyID          string                        `db:"company_id" json:"company_id"`
	Name               string                        `db:"name" json:"name"`
	Type               valueobject.FundingSourceType `db:"type" json:"type"`
	CurrencyCode       string                        `db:"currency_code" json:"currency_code"`
	TotalFacilityLimit string                        `db:"total_facility_limit" json:"total_facility_limit"`
	UtilizedFacility   string                        `db:"utilized_facility" json:"utilized_facility"`
	CreatedAt          time.Time                     `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time                     `db:"updated_at" json:"updated_at"`
}

func (FundingSource) TableName() string {
	return "funding_sources"
}

func BuildFundingSource(companyID, name string, sourceType valueobject.FundingSourceType, currencyCode, totalFacilityLimit string) *FundingSource {
	return &FundingSource{
		ID:                 ulid.Make().String(),
		CompanyID:          companyID,
		Name:               name,
		Type:               sourceType,
		CurrencyCode:       currencyCode,
		TotalFacilityLimit: totalFacilityLimit,
		UtilizedFacility:   "0.0000",
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

// HasAvailableCapacity checks if adding the amount would keep the utilized facility within the total facility limit.
func (f *FundingSource) HasAvailableCapacity(amount float64) bool {
	limit := decimal.ParseDecimal(f.TotalFacilityLimit)
	utilized := decimal.ParseDecimal(f.UtilizedFacility)
	return (utilized + amount) <= limit
}

// IncrementUtilization increases the utilized facility by the given amount.
func (f *FundingSource) IncrementUtilization(amount float64) {
	utilized := decimal.ParseDecimal(f.UtilizedFacility)
	f.UtilizedFacility = decimal.FormatDecimal(utilized + amount)
}

// DecrementUtilization decreases the utilized facility by the given amount (clamped to 0).
func (f *FundingSource) DecrementUtilization(amount float64) {
	utilized := decimal.ParseDecimal(f.UtilizedFacility)
	newUtilized := utilized - amount
	if newUtilized < 0 {
		newUtilized = 0
	}
	f.UtilizedFacility = decimal.FormatDecimal(newUtilized)
}
