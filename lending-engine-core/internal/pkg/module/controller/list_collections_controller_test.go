package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockListCollectionsUsecase struct {
	mock.Mock
}

func (m *mockListCollectionsUsecase) Execute(ctx context.Context, companyID string) ([]view.CollectionCaseView, error) {
	args := m.Called(ctx, companyID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]view.CollectionCaseView), args.Error(1)
}

func TestListCollectionsController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		companyID      string
		setupMocks     func(m *mockListCollectionsUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			companyID: "comp_123",
			setupMocks: func(m *mockListCollectionsUsecase) {
				m.On("Execute", mock.Anything, "comp_123").Return([]view.CollectionCaseView{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "Failure - usecase error",
			companyID: "comp_123",
			setupMocks: func(m *mockListCollectionsUsecase) {
				m.On("Execute", mock.Anything, "comp_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockListCollectionsUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewListCollectionsController(m)

			req := httptest.NewRequest("GET", "/collection-cases", nil)
			if tt.companyID != "" {
				// Inject company ID in context
				req = req.WithContext(context.WithValue(req.Context(), contextdecorator.CompanyIDContextKey, tt.companyID))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
