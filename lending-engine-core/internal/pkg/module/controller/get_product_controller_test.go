package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/module/application/view"
	"github.com/crediq/core/internal/pkg/module/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockGetProductUsecase struct {
	mock.Mock
}

func (m *mockGetProductUsecase) Execute(ctx context.Context, id string) (*view.ProductView, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*view.ProductView), args.Error(1)
}

func TestGetProductController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		productID      string
		setupMocks     func(m *mockGetProductUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			productID: "prod_123",
			setupMocks: func(m *mockGetProductUsecase) {
				m.On("Execute", mock.Anything, "prod_123").Return(&view.ProductView{
					ID:   "prod_123",
					Name: "test product",
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			productID:      "",
			setupMocks:     func(m *mockGetProductUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			productID: "prod_123",
			setupMocks: func(m *mockGetProductUsecase) {
				m.On("Execute", mock.Anything, "prod_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockGetProductUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewGetProductController(m)

			req := httptest.NewRequest("GET", "/products/"+tt.productID, nil)
			if tt.productID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.productID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
