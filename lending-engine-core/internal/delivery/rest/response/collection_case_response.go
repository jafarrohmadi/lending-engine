package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
)

type CollectionCaseResponse struct {
	ID              string    `json:"id"`
	CompanyID       string    `json:"company_id"`
	AccountID       string    `json:"account_id"`
	Status          string    `json:"status"`
	DPDBucket       int       `json:"dpd_bucket"`
	AssignedAmount  string    `json:"assigned_amount"`
	AssignedAgentID string    `json:"assigned_agent_id"`
	CreatedAt       time.Time `json:"created_at"`
}

func BuildCollectionCaseResponse(c *aggregate.CollectionCase) *CollectionCaseResponse {
	return &CollectionCaseResponse{
		ID:              c.ID,
		CompanyID:       c.CompanyID,
		AccountID:       c.AccountID,
		Status:          string(c.Status),
		DPDBucket:       c.DPDBucket,
		AssignedAmount:  c.AssignedAmount,
		AssignedAgentID: c.AssignedAgentID,
		CreatedAt:       c.CreatedAt,
	}
}

type CollectionCaseDetailsResponse struct {
	*CollectionCaseResponse
	Actions []*CollectionActionResponse `json:"actions"`
}
