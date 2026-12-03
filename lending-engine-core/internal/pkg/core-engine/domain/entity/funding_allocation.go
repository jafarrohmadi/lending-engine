package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/pkg/util/decimal"
)

type FundingAllocation struct {
	ID                   string                       `db:"id" json:"id"`
	CompanyID            string                       `db:"company_id" json:"company_id"`
	AccountID            string                       `db:"account_id" json:"account_id"`
	FundingSourceID      string                       `db:"funding_source_id" json:"funding_source_id"`
	AllocationPercentage string                       `db:"allocation_percentage" json:"allocation_percentage"`
	AllocatedAmount      string                       `db:"allocated_amount" json:"allocated_amount"`
	Status               valueobject.AllocationStatus `db:"status" json:"status"`
	CreatedAt            time.Time                    `db:"created_at" json:"created_at"`
	UpdatedAt            time.Time                    `db:"updated_at" json:"updated_at"`
}

func (FundingAllocation) TableName() string {
	return "funding_allocations"
}

// IncrementAllocatedAmount increases the allocated amount by the given amount.
func (a *FundingAllocation) IncrementAllocatedAmount(amount float64) {
	allocated := decimal.ParseDecimal(a.AllocatedAmount)
	a.AllocatedAmount = decimal.FormatDecimal(allocated + amount)
}

// DecrementAllocatedAmount decreases the allocated amount by the given amount (clamped to 0).
func (a *FundingAllocation) DecrementAllocatedAmount(amount float64) {
	allocated := decimal.ParseDecimal(a.AllocatedAmount)
	newAllocated := allocated - amount
	if newAllocated < 0 {
		newAllocated = 0
	}
	a.AllocatedAmount = decimal.FormatDecimal(newAllocated)
}
