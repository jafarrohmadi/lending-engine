package aggregate

import (
	"time"

	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
	"github.com/oklog/ulid/v2"
)

type Company struct {
	ID        string                    `db:"id" json:"id"`
	Name      string                    `db:"name" json:"name"`
	Status    valueobject.CompanyStatus `db:"status" json:"status"`
	CreatedAt time.Time                 `db:"created_at" json:"created_at"`
}

func (Company) TableName() string {
	return "companies"
}

func BuildCompany(reqName string) *Company {
	return &Company{
		ID:        ulid.Make().String(),
		Name:      reqName,
		Status:    valueobject.CompanyStatusActive,
		CreatedAt: time.Now(),
	}
}
