package command

type CreateCollectionCaseCommand struct {
	CompanyID       string
	AccountID       string
	DPDBucket       int
	AssignedAmount  string
	AssignedAgentID string
}

type CreateCollectionActionCommand struct {
	CaseID     string
	ActionType string
	Notes      string
}
