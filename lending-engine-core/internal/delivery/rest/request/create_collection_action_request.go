package request

type CreateCollectionActionRequest struct {
	ActionType string `json:"action_type" validate:"required"`
	Notes      string `json:"notes"`
}
