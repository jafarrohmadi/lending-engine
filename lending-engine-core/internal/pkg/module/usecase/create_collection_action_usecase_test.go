package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/crediq/core/internal/pkg/module/repository"
	"github.com/crediq/core/internal/pkg/module/repository/mocks"
	"github.com/crediq/core/internal/pkg/module/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateCollectionActionUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository)
		cmd       command.CreateCollectionActionCommand
		check     func(t *testing.T, res *entity.CollectionAction, err error)
	}{
		{
			name: "Success create collection action",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				collectionCase := &aggregate.CollectionCase{
					ID: "case-123",
				}
				collectionRepo.On("GetCaseByID", mock.Anything, "case-123").Return(collectionCase, nil).Once()
				collectionRepo.On("CreateAction", mock.Anything, mock.Anything).Return(nil).Once()
				uow.On("CollectionRepo").Return(collectionRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.CreateCollectionActionCommand{
				CaseID:     "case-123",
				ActionType: "CALL",
				Notes:      "Called the customer",
			},
			check: func(t *testing.T, res *entity.CollectionAction, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "case-123", res.CollectionCaseID)
			},
		},
		{
			name: "Failure - case not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, collectionRepo *mocks.CollectionRepository) {
				collectionRepo.On("GetCaseByID", mock.Anything, "case-123").Return(nil, errors.New("not found")).Once()
				uow.On("CollectionRepo").Return(collectionRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("not found")).Once()
			},
			cmd: command.CreateCollectionActionCommand{
				CaseID: "case-123",
			},
			check: func(t *testing.T, res *entity.CollectionAction, err error) {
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

			uc := usecase.NewCreateCollectionActionUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			collectionRepo.AssertExpectations(t)
		})
	}
}
