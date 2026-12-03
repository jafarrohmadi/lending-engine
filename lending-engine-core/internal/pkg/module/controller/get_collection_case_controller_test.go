package controller_test

import (
	"context"
	"database/sql"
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

type mockGetCollectionCaseUsecase struct {
	mock.Mock
}

func (m *mockGetCollectionCaseUsecase) Execute(ctx context.Context, id string) (*view.CollectionCaseDetailsView, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*view.CollectionCaseDetailsView), args.Error(1)
}

func TestGetCollectionCaseController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		caseID         string
		setupMocks     func(m *mockGetCollectionCaseUsecase)
		expectedStatus int
	}{
		{
			name:   "Success",
			caseID: "case_123",
			setupMocks: func(m *mockGetCollectionCaseUsecase) {
				m.On("Execute", mock.Anything, "case_123").Return(&view.CollectionCaseDetailsView{
					Case: &view.CollectionCaseView{
						ID:        "case_123",
						AccountID: "acc_123",
					},
					Actions: []*view.CollectionActionView{},
				}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - empty ID",
			caseID:         "",
			setupMocks:     func(m *mockGetCollectionCaseUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Failure - not found",
			caseID: "case_123",
			setupMocks: func(m *mockGetCollectionCaseUsecase) {
				m.On("Execute", mock.Anything, "case_123").Return(nil, sql.ErrNoRows).Once()
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:   "Failure - usecase error",
			caseID: "case_123",
			setupMocks: func(m *mockGetCollectionCaseUsecase) {
				m.On("Execute", mock.Anything, "case_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockGetCollectionCaseUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewGetCollectionCaseController(m)

			req := httptest.NewRequest("GET", "/collection-cases/"+tt.caseID, nil)
			if tt.caseID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.caseID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
