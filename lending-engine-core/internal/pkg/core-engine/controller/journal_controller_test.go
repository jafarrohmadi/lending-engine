package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockJournalUsecase struct {
	mock.Mock
}

func (m *mockJournalUsecase) ListJournalEntries(ctx context.Context, companyID string, accountID string) ([]entity.JournalEntry, error) {
	args := m.Called(ctx, companyID, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.JournalEntry), args.Error(1)
}

func TestJournalController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		companyID      string
		accountID      string
		setupMocks     func(m *mockJournalUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			companyID: "comp_123",
			accountID: "acc_123",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_123", "acc_123").Return([]entity.JournalEntry{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - missing company ID",
			companyID:      "",
			accountID:      "acc_123",
			setupMocks:     func(m *mockJournalUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			companyID: "comp_123",
			accountID: "acc_123",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_123", "acc_123").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockJournalUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewJournalController(m)

			url := "/journal-entries"
			if tt.companyID != "" {
				url += "?company_id=" + tt.companyID
			}
			if tt.accountID != "" {
				if tt.companyID == "" {
					url += "?account_id=" + tt.accountID
				} else {
					url += "&account_id=" + tt.accountID
				}
			}

			req := httptest.NewRequest("GET", url, nil)
			w := httptest.NewRecorder()
			ctrl.Handle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
