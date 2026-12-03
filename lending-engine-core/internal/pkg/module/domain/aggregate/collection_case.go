package aggregate

import (
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
	"github.com/oklog/ulid/v2"
)

type CollectionCase struct {
	ID              string                       `db:"id" json:"id"`
	CompanyID       string                       `db:"company_id" json:"company_id"`
	AccountID       string                       `db:"account_id" json:"account_id"`
	Status          valueobject.CollectionStatus `db:"status" json:"status"`
	DPDBucket       int                          `db:"dpd_bucket" json:"dpd_bucket"`
	AssignedAmount  string                       `db:"assigned_amount" json:"assigned_amount"`
	AssignedAgentID string                       `db:"assigned_agent_id" json:"assigned_agent_id"`
	CreatedAt       time.Time                    `db:"created_at" json:"created_at"`
}

func (CollectionCase) TableName() string {
	return "collection_cases"
}

func BuildCollectionCase(companyID, accountID string, dpdBucket int, assignedAmount, assignedAgentID string) *CollectionCase {
	return &CollectionCase{
		ID:              ulid.Make().String(),
		CompanyID:       companyID,
		AccountID:       accountID,
		Status:          valueobject.CollectionStatusOpen,
		DPDBucket:       dpdBucket,
		AssignedAmount:  assignedAmount,
		AssignedAgentID: assignedAgentID,
		CreatedAt:       time.Now(),
	}
}
