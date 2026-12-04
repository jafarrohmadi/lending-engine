package controller_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/pkg/contextdecorator"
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

func journalRequest(url, tenantID, role string) *http.Request {
	req := httptest.NewRequest("GET", url, nil)
	ctx := req.Context()
	if tenantID != "" {
		ctx = contextdecorator.NewContextDecorator().SetCompanyIDCtx(ctx, tenantID)
	}
	if role != "" {
		ctx = middleware.WithAuthClaims(ctx, &middleware.AuthClaims{UserID: "u1", CompanyID: tenantID, Role: role})
	}
	return req.WithContext(ctx)
}

func TestJournalController_Handle(t *testing.T) {
	tests := []struct {
		name           string
		url            string
		tenantID       string
		role           string
		setupMocks     func(m *mockJournalUsecase)
		expectedStatus int
	}{
		{
			name:     "uses the tenant from the context, no query parameter needed",
			url:      "/journal-entries?account_id=acc_1",
			tenantID: "comp_1", role: "OPS",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_1", "acc_1").Return([]entity.JournalEntry{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:     "a company_id equal to the tenant is accepted",
			url:      "/journal-entries?company_id=comp_1",
			tenantID: "comp_1", role: "OPS",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_1", "").Return([]entity.JournalEntry{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:     "another company_id is refused for a non-admin (F-09)",
			url:      "/journal-entries?company_id=comp_2",
			tenantID: "comp_1", role: "OPS",
			setupMocks:     func(m *mockJournalUsecase) {},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:     "another company_id is refused when there is no authenticated user",
			url:      "/journal-entries?company_id=comp_2",
			tenantID: "comp_1", role: "",
			setupMocks:     func(m *mockJournalUsecase) {},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:     "an ADMIN may name another company",
			url:      "/journal-entries?company_id=comp_2",
			tenantID: "comp_1", role: "ADMIN",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_2", "").Return([]entity.JournalEntry{}, nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "no tenant at all is a bad request",
			url:            "/journal-entries",
			tenantID:       "",
			setupMocks:     func(m *mockJournalUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:     "usecase error is a 500",
			url:      "/journal-entries",
			tenantID: "comp_1", role: "OPS",
			setupMocks: func(m *mockJournalUsecase) {
				m.On("ListJournalEntries", mock.Anything, "comp_1", "").Return(nil, errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockJournalUsecase{}
			tt.setupMocks(m)
			ctrl := controller.NewJournalController(m)

			w := httptest.NewRecorder()
			ctrl.Handle(w, journalRequest(tt.url, tt.tenantID, tt.role))

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}
