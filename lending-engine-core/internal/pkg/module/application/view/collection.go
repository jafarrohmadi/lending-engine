package view

import "time"

type CollectionCaseView struct {
	ID              string
	CompanyID       string
	AccountID       string
	Status          string
	DPDBucket       int
	AssignedAmount  string
	AssignedAgentID string
	CreatedAt       time.Time
}

type CollectionActionView struct {
	ID               string
	CollectionCaseID string
	ActionType       string
	Notes            string
	CreatedAt        time.Time
}

type CollectionCaseDetailsView struct {
	Case    *CollectionCaseView
	Actions []*CollectionActionView
}
