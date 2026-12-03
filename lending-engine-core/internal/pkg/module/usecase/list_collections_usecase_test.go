package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestListCollectionsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository)
		companyID string
		check     func(t *testing.T, res []view.CollectionCaseView, err error)
	}{
		{
			name: "Success list collections",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				cases := []aggregate.CollectionCase{
					{
						ID:              "case-1",
						CompanyID:       "comp-123",
						AccountID:       "acc-456",
						Status:          valueobject.CollectionStatusOpen,
						DPDBucket:       1,
						AssignedAmount:  "100.0000",
						AssignedAgentID: "agent-1",
						CreatedAt:       time.Now(),
					},
				}
				collectionRepo.On("ListCases", mock.Anything, "comp-123").Return(cases, nil).Once()
				uow.On("CollectionRepo").Return(collectionRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			companyID: "comp-123",
			check: func(t *testing.T, res []view.CollectionCaseView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "case-1", res[0].ID)
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				collectionRepo.On("ListCases", mock.Anything, "comp-123").Return([]aggregate.CollectionCase(nil), errors.New("db error")).Once()
				uow.On("CollectionRepo").Return(collectionRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			companyID: "comp-123",
			check: func(t *testing.T, res []view.CollectionCaseView, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			collectionRepo := &mocks.CollectionRepository{}

			tt.setupMocks(txManager, uow, collectionRepo)

			uc := usecase.NewListCollectionsUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.companyID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			collectionRepo.AssertExpectations(t)
		})
	}
}
