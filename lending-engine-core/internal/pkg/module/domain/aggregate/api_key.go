package aggregate

import (
	"time"
)

type APIKey struct {
	ID          string    `db:"id" json:"id"`
	CompanyID   string    `db:"company_id" json:"company_id"`
	KeyHash     string    `db:"key_hash" json:"key_hash"`
	Name        string    `db:"name" json:"name"`
	Permissions string    `db:"permissions" json:"permissions"`
	ExpiresAt   time.Time `db:"expires_at" json:"expires_at"`
}

func (APIKey) TableName() string {
	return "api_keys"
}
