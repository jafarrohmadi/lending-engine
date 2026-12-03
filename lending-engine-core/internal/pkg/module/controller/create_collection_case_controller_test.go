package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateCollectionCaseUsecase struct {
	mock.Mock
}

func (m *mockCreateCollectionCaseUsecase) Execute(ctx context.Context, cmd command.CreateCollectionCaseCommand) (*aggregate.CollectionCase, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.CollectionCase), args.Error(1)
}

func TestCreateCollectionCaseController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockCreateCollectionCaseUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"account_id": "acc_123", "dpd_bucket": 1, "assigned_amount": "5000", "assigned_agent_id": "agent_123"}`,
			setupMocks: func(m *mockCreateCollectionCaseUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.CollectionCase{
					ID: "case_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateCollectionCaseUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"account_id": "acc_123", "dpd_bucket": 1, "assigned_amount": "5000", "assigned_agent_id": "agent_123"}`,
			setupMocks: func(m *mockCreateCollectionCaseUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateCollectionCaseUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateCollectionCaseController(m)

			req := httptest.NewRequest("POST", "/collection-cases", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
