package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/core-engine/repository/mocks"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateFundingSourceUsecase_Execute(t *testing.T) {
	tests := []struct {
		name        string
		cmd         command.CreateFundingSourceCommand
		mockSetup   func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, fundingRepo *mocks.FundingRepository)
		expectedErr string
	}{
		{
			name: "Success",
			cmd: command.CreateFundingSourceCommand{
				CompanyID:          "comp-123",
				Name:               "Test Bank Funder",
				Type:               "BANK",
				CurrencyCode:       "IDR",
				TotalFacilityLimit: "10000000.0000",
			},
			mockSetup: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, fundingRepo *mocks.FundingRepository) {
				fundingRepo.On("CreateSource", mock.Anything, mock.AnythingOfType("*aggregate.FundingSource")).
					Return(nil).Once()
				
				uow.On("FundingRepo").Return(fundingRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) {
						fn := args.Get(1).(func(repository.UnitOfWork) error)
						err := fn(uow)
						assert.NoError(t, err)
					}).
					Return(nil).Once()
			},
			expectedErr: "",
		},
		{
			name: "Repository Error",
			cmd: command.CreateFundingSourceCommand{
				CompanyID:          "comp-123",
				Name:               "Test Bank Funder",
				Type:               "BANK",
				CurrencyCode:       "IDR",
				TotalFacilityLimit: "10000000.0000",
			},
			mockSetup: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, fundingRepo *mocks.FundingRepository) {
				fundingRepo.On("CreateSource", mock.Anything, mock.AnythingOfType("*aggregate.FundingSource")).
					Return(errors.New("db error")).Once()
				
				uow.On("FundingRepo").Return(fundingRepo).Once()

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).
					Run(func(args mock.Arguments) {
						fn := args.Get(1).(func(repository.UnitOfWork) error)
						_ = fn(uow) // error is returned by ExecuteInTx
					}).
					Return(errors.New("db error")).Once()
			},
			expectedErr: "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			fundingRepo := &mocks.FundingRepository{}

			tt.mockSetup(txManager, uow, fundingRepo)

			uc := usecase.NewCreateFundingSourceUsecase(txManager)
			source, err := uc.Execute(context.Background(), tt.cmd)

			if tt.expectedErr != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErr)
				assert.Nil(t, source)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, source)
				assert.Equal(t, tt.cmd.CompanyID, source.CompanyID)
				assert.Equal(t, tt.cmd.Name, source.Name)
				assert.Equal(t, valueobject.FundingSourceType(tt.cmd.Type), source.Type)
				assert.Equal(t, tt.cmd.CurrencyCode, source.CurrencyCode)
				assert.Equal(t, tt.cmd.TotalFacilityLimit, source.TotalFacilityLimit)
				assert.Equal(t, "0.0000", source.UtilizedFacility)
			}

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			fundingRepo.AssertExpectations(t)
		})
	}
}
