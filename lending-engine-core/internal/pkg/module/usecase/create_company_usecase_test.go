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

func TestCreateCompanyUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, companyRepo *mocks.CompanyRepository)
		cmd       command.CreateCompanyCommand
		check     func(t *testing.T, res *aggregate.Company, err error)
	}{
		{
			name: "Success create company",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, companyRepo *mocks.CompanyRepository) {
				companyRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				uow.On("CompanyRepo").Return(companyRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.CreateCompanyCommand{
				Name: "Google",
			},
			check: func(t *testing.T, res *aggregate.Company, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "Google", res.Name)
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, companyRepo *mocks.CompanyRepository) {
				companyRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()
				uow.On("CompanyRepo").Return(companyRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("db error")).Once()
			},
			cmd: command.CreateCompanyCommand{},
			check: func(t *testing.T, res *aggregate.Company, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			companyRepo := &mocks.CompanyRepository{}

			tt.setupMocks(txManager, uow, companyRepo)

			uc := usecase.NewCreateCompanyUsecase(txManager)
			res, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			companyRepo.AssertExpectations(t)
		})
	}
}
