package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type ListProductsUsecase interface {
	Execute(ctx context.Context, companyID string) ([]view.ProductView, error)
}

type listProductsUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListProductsUsecase(tm repository.TransactionManager) ListProductsUsecase {
	return &listProductsUsecaseImpl{txManager: tm}
}

func (u *listProductsUsecaseImpl) Execute(ctx context.Context, companyID string) ([]view.ProductView, error) {
	uow := u.txManager.ReadOnlyUOW()
	products, err := uow.ProductRepo().ListByCompanyID(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}

	views := make([]view.ProductView, len(products))
	for i := range products {
		views[i] = view.ProductView{
			ID:                 products[i].ID,
			CompanyID:          products[i].CompanyID,
			Name:               products[i].Name,
			RepaymentStructure: string(products[i].RepaymentStructure),
			CurrencyCode:       products[i].CurrencyCode,
			InterestRate:       products[i].InterestRate,
		}
	}
	return views, nil
}
