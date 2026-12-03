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

func TestListSchedulesUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository)
		accountID string
		check     func(t *testing.T, res []view.ScheduleView, err error)
	}{
		{
			name: "Success list schedules",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository) {
				account := &aggregate.CreditAccount{
					ID: "acc-123",
				}
				schedules := []entity.InstallmentSchedule{
					{
						ID:                "sched-1",
						InstallmentNumber: 1,
						DueDate:           time.Now(),
						State:             "PENDING",
					},
				}
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(account, nil).Once()
				scheduleRepo.On("ListByAccountID", mock.Anything, "acc-123").Return(schedules, nil).Once()

				uow.On("AccountRepo").Return(accountRepo)
				uow.On("ScheduleRepo").Return(scheduleRepo)

				txManager.On("ReadOnlyUOW").Return(uow).Twice()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.ScheduleView, err error) {
				assert.NoError(t, err)
				assert.Len(t, res, 1)
				assert.Equal(t, "sched-1", res[0].ID)
			},
		},
		{
			name: "Failure - account not found",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, accountRepo *mocks.AccountRepository, scheduleRepo *mocks.ScheduleRepository) {
				accountRepo.On("GetByID", mock.Anything, "acc-123").Return(nil, errors.New("not found")).Once()
				uow.On("AccountRepo").Return(accountRepo).Once()
				txManager.On("ReadOnlyUOW").Return(uow).Once()
			},
			accountID: "acc-123",
			check: func(t *testing.T, res []view.ScheduleView, err error) {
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
			scheduleRepo := &mocks.ScheduleRepository{}

			tt.setupMocks(txManager, uow, accountRepo, scheduleRepo)

			uc := usecase.NewListSchedulesUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.accountID)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			accountRepo.AssertExpectations(t)
			scheduleRepo.AssertExpectations(t)
		})
	}
}
