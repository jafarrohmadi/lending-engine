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

type mockCreateCompanyUsecase struct {
	mock.Mock
}

func (m *mockCreateCompanyUsecase) Execute(ctx context.Context, cmd command.CreateCompanyCommand) (*aggregate.Company, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.Company), args.Error(1)
}

func TestCreateCompanyController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockCreateCompanyUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"name": "test company"}`,
			setupMocks: func(m *mockCreateCompanyUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.Company{
					ID: "comp_123",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateCompanyUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"name": "test company"}`,
			setupMocks: func(m *mockCreateCompanyUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateCompanyUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateCompanyController(m)

			req := httptest.NewRequest("POST", "/companies", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
