package usecase_test

import (
	"github.com/crediq/core/pkg/safeurl"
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

func TestRegisterWebhookUsecase_Execute(t *testing.T) {
	tests := []struct {
		name      string
		setupMocks func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, webhookRepo *mocks.WebhookRepository)
		cmd       command.RegisterWebhookCommand
		check     func(t *testing.T, res *aggregate.WebhookEndpoint, events []string, err error)
	}{
		{
			name: "Success register webhook",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, webhookRepo *mocks.WebhookRepository) {
				webhookRepo.On("Create", mock.Anything, mock.Anything).Return(nil).Once()
				uow.On("WebhookRepo").Return(webhookRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.NoError(t, err)
				}).Return(nil).Once()
			},
			cmd: command.RegisterWebhookCommand{
				CompanyID: "comp-123",
				URL:       "https://203.0.113.10/hook",
				Events:    []string{"ACCOUNT_APPROVED"},
			},
			check: func(t *testing.T, res *aggregate.WebhookEndpoint, events []string, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, res)
				assert.Equal(t, "https://203.0.113.10/hook", res.URL)
				assert.Len(t, events, 1)
				assert.Equal(t, "ACCOUNT_APPROVED", events[0])
				assert.NotEmpty(t, res.Secret)
			},
		},
		{
			name: "Failure - db error",
			setupMocks: func(txManager *mocks.TransactionManager, uow *mocks.UnitOfWork, webhookRepo *mocks.WebhookRepository) {
				webhookRepo.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error")).Once()
				uow.On("WebhookRepo").Return(webhookRepo)

				txManager.On("ExecuteInTx", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
					fn := args.Get(1).(func(repository.UnitOfWork) error)
					err := fn(uow)
					assert.Error(t, err)
				}).Return(errors.New("db error")).Once()
			},
			cmd: command.RegisterWebhookCommand{CompanyID: "comp-123", URL: "https://203.0.113.10/hook", Events: []string{"ACCOUNT_APPROVED"}},
			check: func(t *testing.T, res *aggregate.WebhookEndpoint, events []string, err error) {
				assert.Error(t, err)
				assert.Nil(t, res)
				assert.Nil(t, events)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uow := &mocks.UnitOfWork{}
			webhookRepo := &mocks.WebhookRepository{}

			tt.setupMocks(txManager, uow, webhookRepo)

			uc := usecase.NewRegisterWebhookUsecase(txManager)
			res, events, err := uc.Execute(context.Background(), tt.cmd)

			tt.check(t, res, events, err)

			txManager.AssertExpectations(t)
			uow.AssertExpectations(t)
			webhookRepo.AssertExpectations(t)
		})
	}
}

// F-20: a webhook URL is called by this server, so internal targets are refused and nothing is saved.
func TestRegisterWebhookUsecase_RefusesInternalTargets(t *testing.T) {
	t.Setenv("WEBHOOK_ALLOW_PRIVATE_TARGETS", "")
	for _, target := range []string{
		"http://127.0.0.1:8080/hook",
		"http://localhost:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/hook",
		"http://postgres:5432/",
		"file:///etc/passwd",
		"https://user:pass@203.0.113.10/hook",
	} {
		t.Run(target, func(t *testing.T) {
			txManager := &mocks.TransactionManager{}
			uc := usecase.NewRegisterWebhookUsecase(txManager)

			res, events, err := uc.Execute(context.Background(), command.RegisterWebhookCommand{CompanyID: "c", URL: target, Events: []string{"X"}})

			assert.ErrorIs(t, err, safeurl.ErrUnsafeURL)
			assert.Nil(t, res)
			assert.Nil(t, events)
			txManager.AssertNotCalled(t, "ExecuteInTx", mock.Anything, mock.Anything)
		})
	}
}
