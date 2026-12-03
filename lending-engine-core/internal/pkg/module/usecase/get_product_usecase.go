package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type GetProductUsecase interface {
	Execute(ctx context.Context, id string) (*view.ProductView, error)
}

type getProductUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewGetProductUsecase(tm repository.TransactionManager) GetProductUsecase {
	return &getProductUsecaseImpl{txManager: tm}
}

func (u *getProductUsecaseImpl) Execute(ctx context.Context, id string) (*view.ProductView, error) {
	uow := u.txManager.ReadOnlyUOW()
	product, err := uow.ProductRepo().GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return &view.ProductView{
		ID:                 product.ID,
		CompanyID:          product.CompanyID,
		Name:               product.Name,
		RepaymentStructure: string(product.RepaymentStructure),
		CurrencyCode:       product.CurrencyCode,
		InterestRate:       product.InterestRate,
	}, nil
}
