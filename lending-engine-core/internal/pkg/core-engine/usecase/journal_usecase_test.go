package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestJournalUsecase_ListJournalEntries(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, journalRepo *mocks.JournalRepository)
		companyID string
		accountID string
		check     func(t *testing.T, res []entity.JournalEntry, err error)
	}{
		{
			name: "Success list journal entries",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, journalRepo *mocks.JournalRepository) {
				entries := []entity.JournalEntry{
					{ID: "entry-1"},
				}
				journalRepo.On("List", mock.Anything, "comp-456", "acc-123").Return(entries, nil).Once()
				uow.On("JournalRepo").Return(journalRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			companyID: "comp-456",
			accountID: "acc-123",
			check: func(t *testing.T, res []entity.JournalEntry, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
			},
		},
		{
			name: "Failure list journal entries",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, journalRepo *mocks.JournalRepository) {
				journalRepo.On("List", mock.Anything, "comp-456", "acc-123").Return([]entity.JournalEntry(nil), errors.New("db error")).Once()
				uow.On("JournalRepo").Return(journalRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("db error")).Once()
			},
			companyID: "comp-456",
			accountID: "acc-123",
			check: func(t *testing.T, res []entity.JournalEntry, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			journalRepo := &mocks.JournalRepository{}

			tt.setupMocks(txManager, uow, journalRepo)

			uc := usecase.NewJournalUsecase(txManager)
			res, err := uc.ListJournalEntries(context.Background(), tt.companyID, tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			journalRepo.AssertExpectations(t)
		})
	}
}
