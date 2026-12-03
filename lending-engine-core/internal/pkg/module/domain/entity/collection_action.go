package entity

import (
	"time"
)

type CollectionAction struct {
	ID               string    `db:"id" json:"id"`
	CollectionCaseID string    `db:"collection_case_id" json:"collection_case_id"`
	ActionType       string    `db:"action_type" json:"action_type"`
	Notes            string    `db:"notes" json:"notes"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
}

func (CollectionAction) TableName() string {
	return "collection_actions"
}
