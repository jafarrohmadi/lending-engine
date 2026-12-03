package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateFundingSourceUsecase struct {
	mock.Mock
}

func (m *mockCreateFundingSourceUsecase) Execute(ctx context.Context, cmd command.CreateFundingSourceCommand) (*aggregate.FundingSource, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.FundingSource), args.Error(1)
}

func TestCreateFundingSourceController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		setupMocks     func(m *mockCreateFundingSourceUsecase)
		expectedStatus int
	}{
		{
			name: "Success",
			body: `{"name": "Bank A", "type": "BANK", "currency_code": "IDR", "total_facility_limit": "1000000000"}`,
			setupMocks: func(m *mockCreateFundingSourceUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&aggregate.FundingSource{
					ID:                 "fs_123",
					Name:               "Bank A",
					TotalFacilityLimit: "1000000000",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - invalid request body",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateFundingSourceUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "Failure - usecase error",
			body: `{"name": "Bank A", "type": "BANK", "currency_code": "IDR", "total_facility_limit": "1000000000"}`,
			setupMocks: func(m *mockCreateFundingSourceUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateFundingSourceUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateFundingSourceController(m)

			req := httptest.NewRequest("POST", "/funding", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
