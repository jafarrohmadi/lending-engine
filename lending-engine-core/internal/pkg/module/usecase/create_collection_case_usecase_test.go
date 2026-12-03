package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateCollectionCaseUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository)
		cmd       command.CreateCollectionCaseCommand
		check     func(t *testing.T, res *aggregate.CollectionCase, err error)
	}{
		{
			name: "Success create collection case",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				collectionRepo.On("CreateCase", mock.Anything, mock.Anything).Return(nil).Once()
				uow.On("CollectionRepo").Return(collectionRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.CreateCollectionCaseCommand{
				CompanyID:       "comp-123",
				AccountID:       "acc-456",
				DPDBucket:       1,
				AssignedAmount:  "1000.0000",
				AssignedAgentID: "agent-789",
			},
			check: func(t *testing.T, res *aggregate.CollectionCase, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "comp-123", res.CompanyID)
				assert.Equal(t, "acc-456", res.AccountID)
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				collectionRepo.On("CreateCase", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()
				uow.On("CollectionRepo").Return(collectionRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("db error")).Once()
			},
			cmd: command.CreateCollectionCaseCommand{},
			check: func(t *testing.T, res *aggregate.CollectionCase, err error) {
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

			uc := usecase.NewCreateCollectionCaseUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			collectionRepo.AssertExpectations(t)
		})
	}
}
