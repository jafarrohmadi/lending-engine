package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCalculateEODUsecase struct {
	mock.Mock
}

func (m *mockCalculateEODUsecase) Execute(ctx context.Context, eodDate time.Time) error {
	args := m.Called(ctx, eodDate)
	return args.Error(0)
}

func (m *mockCalculateEODUsecase) ExecuteForAccount(ctx context.Context, accountID string, eodDate time.Time) error {
	args := m.Called(ctx, accountID, eodDate)
	return args.Error(0)
}

func TestCalculateEODController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		setupMocks     func(m *mockCalculateEODUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			setupMocks: func(m *mockCalculateEODUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "Failure",
			setupMocks: func(m *mockCalculateEODUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCalculateEODUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCalculateEODController(m)

			req := httptest.NewRequest("POST", "/eod/calculate", nil)
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
