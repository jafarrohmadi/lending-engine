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
	"github.com/crediq/core/internal/pkg/module/domain/entity"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCreateCollectionActionUsecase struct {
	mock.Mock
}

func (m *mockCreateCollectionActionUsecase) Execute(ctx context.Context, cmd command.CreateCollectionActionCommand) (*entity.CollectionAction, error) {
	args := m.Called(ctx, cmd)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CollectionAction), args.Error(1)
}

func TestCreateCollectionActionController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		caseID         string
		body           string
		setupMocks     func(m *mockCreateCollectionActionUsecase)
		expectedStatus int
	}{
		{
			name:   "Success",
			caseID: "case_123",
			body:   `{"action_type": "CALL", "notes": "some notes"}`,
			setupMocks: func(m *mockCreateCollectionActionUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(&entity.CollectionAction{
					ID:               "act_123",
					CollectionCaseID: "case_123",
					ActionType:       "CALL",
					Notes:            "some notes",
				}, nil).Once()
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "Failure - missing case ID",
			caseID:         "",
			body:           `{"action_type": "CALL"}`,
			setupMocks:     func(m *mockCreateCollectionActionUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - invalid request body",
			caseID:         "case_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockCreateCollectionActionUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "Failure - usecase error",
			caseID: "case_123",
			body:   `{"action_type": "CALL", "notes": "some notes"}`,
			setupMocks: func(m *mockCreateCollectionActionUsecase) {
				m.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockCreateCollectionActionUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewCreateCollectionActionController(m)

			req := httptest.NewRequest("POST", "/collection-cases/"+tt.caseID+"/actions", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			if tt.caseID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("case_id", tt.caseID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
