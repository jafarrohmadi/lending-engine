package usecase

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type GetCollectionCaseUsecase interface {
	Execute(ctx context.Context, id string) (*view.CollectionCaseDetailsView, error)
}

type getCollectionCaseUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewGetCollectionCaseUsecase(tm repository.TransactionManager) GetCollectionCaseUsecase {
	return &getCollectionCaseUsecaseImpl{txManager: tm}
}

func (u *getCollectionCaseUsecaseImpl) Execute(ctx context.Context, id string) (*view.CollectionCaseDetailsView, error) {
	uow := u.txManager.ReadOnlyUOW()
	cCase, err := uow.CollectionRepo().GetCaseByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if cCase == nil {
		return nil, sql.ErrNoRows
	}

	actions, err := uow.CollectionRepo().ListActionsByCaseID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to list actions for collection case: %w", err)
	}

	caseView := &view.CollectionCaseView{
		ID:              cCase.ID,
		CompanyID:       cCase.CompanyID,
		AccountID:       cCase.AccountID,
		Status:          string(cCase.Status),
		DPDBucket:       cCase.DPDBucket,
		AssignedAmount:  cCase.AssignedAmount,
		AssignedAgentID: cCase.AssignedAgentID,
		CreatedAt:       cCase.CreatedAt,
	}

	actionViews := make([]*view.CollectionActionView, len(actions))
	for i := range actions {
		actionViews[i] = &view.CollectionActionView{
			ID:               actions[i].ID,
			CollectionCaseID: actions[i].CollectionCaseID,
			ActionType:       actions[i].ActionType,
			Notes:            actions[i].Notes,
			CreatedAt:        actions[i].CreatedAt,
		}
	}

	return &view.CollectionCaseDetailsView{
		Case:    caseView,
		Actions: actionViews,
	}, nil
}
