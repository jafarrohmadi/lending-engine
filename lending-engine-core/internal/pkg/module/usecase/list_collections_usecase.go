package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type ListCollectionsUsecase interface {
	Execute(ctx context.Context, companyID string) ([]view.CollectionCaseView, error)
}

type listCollectionsUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewListCollectionsUsecase(tm repository.TransactionManager) ListCollectionsUsecase {
	return &listCollectionsUsecaseImpl{txManager: tm}
}

func (u *listCollectionsUsecaseImpl) Execute(ctx context.Context, companyID string) ([]view.CollectionCaseView, error) {
	uow := u.txManager.ReadOnlyUOW()
	cases, err := uow.CollectionRepo().ListCases(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("failed to list collections: %w", err)
	}

	views := make([]view.CollectionCaseView, len(cases))
	for i := range cases {
		views[i] = view.CollectionCaseView{
			ID:              cases[i].ID,
			CompanyID:       cases[i].CompanyID,
			AccountID:       cases[i].AccountID,
			Status:          string(cases[i].Status),
			DPDBucket:       cases[i].DPDBucket,
			AssignedAmount:  cases[i].AssignedAmount,
			AssignedAgentID: cases[i].AssignedAgentID,
			CreatedAt:       cases[i].CreatedAt,
		}
	}
	return views, nil
}
