package response

import (
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/entity"
)

type CollectionActionResponse struct {
	ID               string    `json:"id"`
	CollectionCaseID string    `json:"collection_case_id"`
	ActionType       string    `json:"action_type"`
	Notes            string    `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
}

func BuildCollectionActionResponse(a *entity.CollectionAction) *CollectionActionResponse {
	return &CollectionActionResponse{
		ID:               a.ID,
		CollectionCaseID: a.CollectionCaseID,
		ActionType:       a.ActionType,
		Notes:            a.Notes,
		CreatedAt:        a.CreatedAt,
	}
}
