package usecase_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetCollectionCaseUsecase(t *testing.T) {
	fakeCase := &aggregate.CollectionCase{
		ID:              "case_123",
		CompanyID:       "company_123",
		AccountID:       "acc_123",
		Status:          valueobject.CollectionStatusOpen,
		DPDBucket:       1,
		AssignedAmount:  "1000.0000",
		AssignedAgentID: "agent_123",
		CreatedAt:       time.Now(),
	}

	fakeActions := []entity.CollectionAction{
		{
			ID:               "action_1",
			CollectionCaseID: "case_123",
			ActionType:       "PHONE_CALL",
			Notes:            "Called customer",
			CreatedAt:        time.Now(),
		},
	}

	tests := []struct {
		name       string
		caseID     string
		setupMocks func(tm *mocks.TransactionManager, uow *mocks.UnitOfWork, repo *mocks.CollectionRepository)
		check      func(t *testing.T, resp *view.CollectionCaseDetailsView, err error)
	}{
		{
			name:   "Success get collection case",
			caseID: "case_123",
			setupMocks: func(tm *mocks.TransactionManager, uow *mocks.UnitOfWork, repo *mocks.CollectionRepository) {
				repo.On("GetCaseByID", mock.Anything, "case_123").Return(fakeCase, nil).Once()
				repo.On("ListActionsByCaseID", mock.Anything, "case_123").Return(fakeActions, nil).Once()
				uow.On("CollectionRepo").Return(repo).Twice()
				tm.On("ReadOnlyUOW").Return(uow).Once()
			},
			check: func(t *testing.T, resp *view.CollectionCaseDetailsView, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, resp)
				assert.Equal(t, "case_123", resp.Case.ID)
				assert.Len(t, resp.Actions, 1)
				assert.Equal(t, "action_1", resp.Actions[0].ID)
			},
		},
		{
			name:   "Failure - not found",
			caseID: "case_not_found",
			setupMocks: func(tm *mocks.TransactionManager, uow *mocks.UnitOfWork, repo *mocks.CollectionRepository) {
				repo.On("GetCaseByID", mock.Anything, "case_not_found").Return(nil, sql.ErrNoRows).Once()
				uow.On("CollectionRepo").Return(repo).Once()
				tm.On("ReadOnlyUOW").Return(uow).Once()
			},
			check: func(t *testing.T, resp *view.CollectionCaseDetailsView, err error) {
				assert.Error(t, err)
				assert.True(t, errors.Is(err, sql.ErrNoRows))
				assert.Nil(t, resp)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			repo := &mocks.CollectionRepository{}

			tt.setupMocks(tm, uow, repo)

			uc := usecase.NewGetCollectionCaseUsecase(tm)
			resp, err := uc.Execute(context.Background(), tt.caseID)
			tt.check(t, resp, err)

			tm.AssertExpectations(t)
			uow.AssertExpectations(t)
			repo.AssertExpectations(t)
		})
	}
}
