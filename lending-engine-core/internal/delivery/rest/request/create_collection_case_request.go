package request

type CreateCollectionCaseRequest struct {
	CompanyID       string `json:"-"`
	AccountID       string `json:"account_id" validate:"required"`
	DPDBucket       int    `json:"dpd_bucket" validate:"required,min=1"`
	AssignedAmount  string `json:"assigned_amount" validate:"required"`
	AssignedAgentID string `json:"assigned_agent_id" validate:"required"`
}
