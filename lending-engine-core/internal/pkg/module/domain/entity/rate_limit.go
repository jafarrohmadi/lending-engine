package entity

import (
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
)

type RateLimit struct {
	ID              string                 `db:"id" json:"id"`
	CompanyID       string                 `db:"company_id" json:"company_id"`
	EndpointPattern string                 `db:"endpoint_pattern" json:"endpoint_pattern"`
	RequestLimit    int                    `db:"request_limit" json:"request_limit"`
	WindowSize      valueobject.WindowSize `db:"window_size" json:"window_size"`
	CreatedAt       time.Time              `db:"created_at" json:"created_at"`
}

func (RateLimit) TableName() string {
	return "rate_limits"
}
