package controller_test

import (
	"bytes"
	"context"
	"errors"
	"github.com/crediq/core/pkg/util/decimal"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockDrawdownUsecase struct {
	mock.Mock
}

func (m *mockDrawdownUsecase) Authorize(ctx context.Context, accountID string, amount decimal.Money) (string, error) {
	args := m.Called(ctx, accountID, amount)
	return args.String(0), args.Error(1)
}

func (m *mockDrawdownUsecase) Settle(ctx context.Context, accountID string, drawdownID string, amount decimal.Money) error {
	args := m.Called(ctx, accountID, drawdownID, amount)
	return args.Error(0)
}

func TestDrawdownController_Authorize(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		body           string
		setupMocks     func(m *mockDrawdownUsecase)
		expectedStatus int
	}{
		{
			name:      "Success",
			accountID: "acc_123",
			body:      `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Authorize", mock.Anything, "acc_123", amountOf("500")).Return("draw_123", nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - missing account ID",
			accountID:      "",
			body:           `{"amount": 500}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - invalid body",
			accountID:      "acc_123",
			body:           `{invalid json}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - zero amount",
			accountID:      "acc_123",
			body:           `{"amount": 0}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:      "Failure - usecase error",
			accountID: "acc_123",
			body:      `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Authorize", mock.Anything, "acc_123", amountOf("500")).Return("", errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockDrawdownUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewDrawdownController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/drawdowns/authorize", bytes.NewBufferString(tt.body))
			if tt.accountID != "" {
				rctx := chi.NewRouteContext()
				rctx.URLParams.Add("id", tt.accountID)
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			}

			w := httptest.NewRecorder()
			ctrl.Authorize(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}

func TestDrawdownController_Settle(t *testing.T) {
	tests := []struct {
		name           string
		accountID      string
		drawdownID     string
		body           string
		setupMocks     func(m *mockDrawdownUsecase)
		expectedStatus int
	}{
		{
			name:       "Success with amount",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", amountOf("500")).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "Success with settlement_amount",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"settlement_amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", amountOf("500")).Return(nil).Once()
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Failure - missing params",
			accountID:      "",
			drawdownID:     "",
			body:           `{"amount": 500}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Failure - zero amount",
			accountID:      "acc_123",
			drawdownID:     "draw_123",
			body:           `{"amount": 0}`,
			setupMocks:     func(m *mockDrawdownUsecase) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "Failure - usecase error",
			accountID:  "acc_123",
			drawdownID: "draw_123",
			body:       `{"amount": 500}`,
			setupMocks: func(m *mockDrawdownUsecase) {
				m.On("Settle", mock.Anything, "acc_123", "draw_123", amountOf("500")).Return(errors.New("some error")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &mockDrawdownUsecase{}
			tt.setupMocks(m)

			ctrl := controller.NewDrawdownController(m)

			req := httptest.NewRequest("POST", "/credit-accounts/"+tt.accountID+"/drawdowns/"+tt.drawdownID+"/settle", bytes.NewBufferString(tt.body))
			rctx := chi.NewRouteContext()
			if tt.accountID != "" {
				rctx.URLParams.Add("id", tt.accountID)
			}
			if tt.drawdownID != "" {
				rctx.URLParams.Add("drawdown_id", tt.drawdownID)
			}
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			w := httptest.NewRecorder()
			ctrl.Settle(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			m.AssertExpectations(t)
		})
	}
}

// amountOf matches a Money argument by value (the decoded scale may differ from the literal).
func amountOf(v string) interface{} {
	want := decimal.MustParse(v)
	return mock.MatchedBy(func(m decimal.Money) bool { return m.Equal(want) })
}

// decimal-migration 6.2: amounts are decimal strings; numbers still work during the transition and
// are read exactly; anything else is a 400.
func TestDrawdownController_AmountForms(t *testing.T) {
	cases := []struct {
		body   string
		want   string
		status int
	}{
		{`{"amount": "400000.50"}`, "400000.50", http.StatusOK},
		{`{"amount": 0.1}`, "0.1", http.StatusOK},
		{`{"amount": "12345678901234.5678"}`, "12345678901234.5678", http.StatusOK},
		{`{"amount": "abc"}`, "", http.StatusBadRequest},
		{`{"amount": "-5"}`, "", http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.body, func(t *testing.T) {
			m := new(mockDrawdownUsecase)
			if tc.want != "" {
				m.On("Authorize", mock.Anything, "acc_1", amountOf(tc.want)).Return("dd_1", nil).Once()
			}
			req := httptest.NewRequest(http.MethodPost, "/credit-accounts/acc_1/drawdowns/authorize", bytes.NewBufferString(tc.body))
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", "acc_1")
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			rec := httptest.NewRecorder()

			controller.NewDrawdownController(m).Authorize(rec, req)

			assert.Equal(t, tc.status, rec.Code)
			m.AssertExpectations(t)
		})
	}
}
