package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/application/view"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestListStatementsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, statementRepo *mocks.BillingStatementRepository)
		accountID string
		check     func(t *testing.T, res []view.StatementView, err error)
	}{
		{
			name: "Success list statements",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, statementRepo *mocks.BillingStatementRepository) {
				account := &aggregate.CreditAccount{
					ID: "acc-123",
				}
				statements := []entity.BillingStatement{
					{
						ID:            "stmt-1",
						StatementDate: time.Now(),
						DueDate:       time.Now(),
						State:         "ISSUED",
					},
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				statementRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(statements, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("StatementRepo").Return(statementRepo)

				txManager.On("ReadOnlyUOW").Return(uow).Twice()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.StatementView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "stmt-1", res[0].ID)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, statementRepo *mocks.BillingStatementRepository) {
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.StatementView, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			accountRepo := &mocks.AccountRepository{}
			statementRepo := &mocks.BillingStatementRepository{}

			tt.setupMocks(txManager, uow, accountRepo, statementRepo)

			uc := usecase.NewListStatementsUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			statementRepo.AssertExpectations(t)
		})
	}
}
