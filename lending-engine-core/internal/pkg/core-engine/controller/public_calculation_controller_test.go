package controller_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/controller"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockPublicCalculationUsecase struct {
	mock.Mock
}

func (m *mockPublicCalculationUsecase) Execute(ctx context.Context, productID string, principalStr string, tenorOverride *int, interestRateOverride *string, rateSchedule []analysis.RateScheduleItem, loanCategory string) ([]entity.InstallmentSchedule, error) {
	args := m.Called(ctx, productID, principalStr, tenorOverride, interestRateOverride, rateSchedule, loanCategory)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.InstallmentSchedule), args.Error(1)
}

func (m *mockPublicCalculationUsecase) GetProduct(ctx context.Context, productID string) (*aggregate.CreditProduct, error) {
	args := m.Called(ctx, productID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.CreditProduct), args.Error(1)
}

func TestPublicCalculationController_Handle(t *testing.T) {
	t.Run("ValidationError_MissingFields", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "",
			Principal:       "",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("ProductNotFound", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		m.On("GetProduct", mock.Anything, "prod_123").Return(nil, usecase.ErrProductNotFound).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("Forbidden_NotSimulation", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:           "prod_123",
			IsSimulation: false,
		}
		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("Success", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		schedules := []entity.InstallmentSchedule{
			{
				InstallmentNumber:    1,
				DueDate:              time.Now().AddDate(0, 1, 0),
				ExpectedPrincipalAmt: "2500000.0000",
				ExpectedInterestAmt:  "50000.0000",
			},
			{
				InstallmentNumber:    2,
				DueDate:              time.Now().AddDate(0, 2, 0),
				ExpectedPrincipalAmt: "2500000.0000",
				ExpectedInterestAmt:  "25000.0000",
			},
		}

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}
		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(schedules, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.NewDecoder(w.Body).Decode(&resp)
		assert.NoError(t, err)

		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		assert.Equal(t, "5000000.0000", summary["total_principal"])
		assert.Equal(t, "75000.0000", summary["total_interest"])
		assert.Equal(t, "5075000.0000", summary["total_payment"])

		m.AssertExpectations(t)
	})

	t.Run("RateScheduleNil_InterestRateOverridePresent", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		rateOverride := "0.0800"
		body := controller.PublicCalculationRequest{
			CreditProductID:      "prod_123",
			Principal:            "5000000.0000",
			InterestRateOverride: &rateOverride,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}
		
		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.0800", DurationMonths: nil},
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, &rateOverride, expectedSchedule, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("RateScheduleNil_ProductInterestRatePresent", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1200",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}
		
		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.1200", DurationMonths: nil},
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, expectedSchedule, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("RateScheduleNil_FallbackToFivePercent", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.0000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}
		
		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.0500", DurationMonths: nil},
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, expectedSchedule, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		m.AssertExpectations(t)
	})

	t.Run("IsSyariahNotSent_DefaultFalseAndBungaAssumptions", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, false, summary["is_syariah"])
		
		assumptions := data["assumptions"].([]interface{})
		hasBunga := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && (s == "Bunga mengikuti rata-rata produk KPR saat ini") {
				hasBunga = true
			}
		}
		assert.True(t, hasBunga, "Should have Bunga-related assumptions")
		m.AssertExpectations(t)
	})

	t.Run("IsSyariahTrue_MarginAssumptions", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		isSyariah := true
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			IsSyariah:       &isSyariah,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, true, summary["is_syariah"])
		
		assumptions := data["assumptions"].([]interface{})
		hasMargin := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && (s == "Margin mengikuti rata-rata produk KPR saat ini") {
				hasMargin = true
			}
		}
		assert.True(t, hasMargin, "Should have Margin-related assumptions")
		m.AssertExpectations(t)
	})

	t.Run("BankNameEchoedBack", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		bankName := "Mega Syariah"
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			Bank:            &bankName,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, "Mega Syariah", summary["bank"])
		m.AssertExpectations(t)
	})

	t.Run("RateScheduleEmptyArrayValidationRegressionCheck", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		body := `{"credit_product_id": "prod_123", "principal": "5000000.0000", "rate_schedule": []}`
		buf := bytes.NewBufferString(body)

		req := httptest.NewRequest("POST", "/public/v1/calculate", buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, "VALIDATION_ERROR", resp["error_code"])
	})

	t.Run("RateScheduleInvalidTiersValidationRegressionCheck", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		dur := 12
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			RateSchedule:    []analysis.RateScheduleItem{
				{Rate: "0.05", DurationMonths: &dur},
				{Rate: "0.10", DurationMonths: &dur},
			},
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("the final tier in rate_schedule must have duration_months set to null")).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		assert.Equal(t, "VALIDATION_ERROR", resp["error_code"])
		m.AssertExpectations(t)
	})

	t.Run("SoftFactorsAndReportDepth", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		dept := 2
		thpStr := "10000000.0000"
		emdStr := "500000.0000"
		fullDepth := "FULL"
		emergencyFund := false

		body := controller.PublicCalculationRequest{
			CreditProductID:    "prod_123",
			Principal:          "5000000.0000",
			ReportDepth:        &fullDepth,
			TakeHomePay:        &thpStr,
			ExistingMonthlyDebt: &emdStr,
			Dependents:         &dept,
			LifeChanges:        []string{"PLANNING_CHILDREN"},
			HasEmergencyFund:   &emergencyFund,
		}

		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		schedules := []entity.InstallmentSchedule{
			{
				InstallmentNumber:    1,
				DueDate:              time.Now().AddDate(0, 1, 0),
				ExpectedPrincipalAmt: "2500000.0000",
				ExpectedInterestAmt:  "50000.0000",
			},
		}

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(schedules, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.NewDecoder(w.Body).Decode(&resp)
		assert.NoError(t, err)

		data := resp["data"].(map[string]interface{})
		
		// 1. Stress test should contain household_shock_scenario (since FULL depth and triggered)
		stressTest := data["stress_test"].(map[string]interface{})
		assert.Contains(t, stressTest, "household_shock_scenario")
		hhShock := stressTest["household_shock_scenario"].(map[string]interface{})
		assert.Equal(t, "30%", hhShock["expense_increase_percent"])

		// 2. Advisory notes should be present (since has_emergency_fund=false and life_changes non-empty)
		assert.Contains(t, data, "advisory_notes")
		notes := data["advisory_notes"].([]interface{})
		assert.NotEmpty(t, notes)

		m.AssertExpectations(t)
	})

	t.Run("NewFeaturesCORE1", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		dept := 2
		thpStr := "20000000.0000"
		emdStr := "3000000.0000"
		fullDepth := "FULL"
		emergencyFund := false

		body := controller.PublicCalculationRequest{
			CreditProductID:     "prod_123",
			Principal:           "500000000.0000",
			ReportDepth:         &fullDepth,
			TakeHomePay:         &thpStr,
			ExistingMonthlyDebt: &emdStr,
			Dependents:          &dept,
			LifeChanges:         []string{"PLANNING_CHILDREN"},
			HasEmergencyFund:    &emergencyFund,
		}

		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		schedules := []entity.InstallmentSchedule{
			{
				InstallmentNumber:    1,
				DueDate:              time.Now().AddDate(0, 1, 0),
				ExpectedPrincipalAmt: "4000000.0000",
				ExpectedInterestAmt:  "2000000.0000", // PMT = 6,000,000 DBR = (3M + 6M) / 20M = 45% (> 30%)
			},
		}

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.0500",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 120,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "500000000.0000", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(schedules, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp map[string]interface{}
		err := json.NewDecoder(w.Body).Decode(&resp)
		assert.NoError(t, err)

		data := resp["data"].(map[string]interface{})
		
		// 1. Stress test should contain rate_sensitivity with 5 items
		stressTest := data["stress_test"].(map[string]interface{})
		assert.Contains(t, stressTest, "rate_sensitivity")
		rateSens := stressTest["rate_sensitivity"].([]interface{})
		assert.Equal(t, 5, len(rateSens))

		// 2. Stress test should contain combined_shock_scenario
		assert.Contains(t, stressTest, "combined_shock_scenario")
		combShock := stressTest["combined_shock_scenario"].(map[string]interface{})
		assert.NotEmpty(t, combShock["pmt"])
		assert.NotEmpty(t, combShock["dbr_percent"])

		// 3. Decision options should contain balanced_adjustment and reduce_existing_debt
		assert.Contains(t, data, "decision_options")
		decOptions := data["decision_options"].([]interface{})
		assert.NotEmpty(t, decOptions)

		hasBalanced := false
		hasReduceDebt := false
		for _, opt := range decOptions {
			optMap := opt.(map[string]interface{})
			if optMap["type"] == "balanced_adjustment" {
				hasBalanced = true
			}
			if optMap["type"] == "reduce_existing_debt" {
				hasReduceDebt = true
				assert.NotEmpty(t, optMap["reduce_existing_debt"])
			}
		}
		assert.True(t, hasBalanced, "Should suggest balanced adjustment")
		assert.True(t, hasReduceDebt, "Should suggest reduce existing debt")

		m.AssertExpectations(t)
	})

	t.Run("KTADefaultsAndTenorWarning", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		loanCat := "KTA"
		tenorOverride := 72 // 6 years (> 5 years max)
		bankName := "BCA" // should be ignored for lookup but echoed in summary
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			LoanCategory:    &loanCat,
			TenorOverride:   &tenorOverride,
			Bank:            &bankName,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.1450", DurationMonths: nil}, // MIDPOINT 14.5% FLAT
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", &tenorOverride, mock.Anything, expectedSchedule, "KTA").Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, "KTA", summary["loan_category"])
		assert.Equal(t, "BCA", summary["bank"])
		
		assumptions := data["assumptions"].([]interface{})
		hasWarning := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && s == "Tenor yang diminta melebihi tenor umum produk KTA (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta" {
				hasWarning = true
			}
		}
		assert.True(t, hasWarning, "Should contain KTA tenor override warning")
		m.AssertExpectations(t)
	})

	t.Run("KKBDefaultsAndTenorWarning", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		loanCat := "KKB"
		tenorOverride := 48 // 4 years (> 3 years max)
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			LoanCategory:    &loanCat,
			TenorOverride:   &tenorOverride,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.0350", DurationMonths: nil}, // MIDPOINT 3.5% FLAT
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", &tenorOverride, mock.Anything, expectedSchedule, "KKB").Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, "KKB", summary["loan_category"])
		
		assumptions := data["assumptions"].([]interface{})
		hasWarning := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && s == "Tenor yang diminta melebihi tenor umum produk KKB (maks 3 tahun), estimasi tetap dihitung sesuai tenor yang diminta" {
				hasWarning = true
			}
		}
		assert.True(t, hasWarning, "Should contain KKB tenor override warning")
		m.AssertExpectations(t)
	})

	t.Run("MultigunaDefaultsAndTenorWarning", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		loanCat := "MULTIGUNA"
		tenorOverride := 72 // 6 years (> 5 years max)
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			LoanCategory:    &loanCat,
			TenorOverride:   &tenorOverride,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.1200", DurationMonths: nil}, // MIDPOINT 12.0% DECLINING_BALANCE
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", &tenorOverride, mock.Anything, expectedSchedule, "MULTIGUNA").Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, "MULTIGUNA", summary["loan_category"])
		
		assumptions := data["assumptions"].([]interface{})
		hasWarning := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && s == "Tenor yang diminta melebihi tenor umum produk Multiguna (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta" {
				hasWarning = true
			}
		}
		assert.True(t, hasWarning, "Should contain MULTIGUNA tenor override warning")
		m.AssertExpectations(t)
	})

	t.Run("KURDefaultsAndTenorWarning", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		loanCat := "KUR"
		tenorOverride := 72 // 6 years (> 5 years max)
		body := controller.PublicCalculationRequest{
			CreditProductID: "prod_123",
			Principal:       "5000000.0000",
			LoanCategory:    &loanCat,
			TenorOverride:   &tenorOverride,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.1000",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		expectedSchedule := []analysis.RateScheduleItem{
			{Rate: "0.0600", DurationMonths: nil}, // 6.0% subsidized government rate DECLINING_BALANCE
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "5000000.0000", &tenorOverride, mock.Anything, expectedSchedule, "KUR").Return([]entity.InstallmentSchedule{}, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		summary := data["summary"].(map[string]interface{})
		
		assert.Equal(t, "KUR", summary["loan_category"])
		
		assumptions := data["assumptions"].([]interface{})
		hasWarning := false
		for _, a := range assumptions {
			if s, ok := a.(string); ok && s == "Tenor yang diminta melebihi tenor umum produk KUR (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta" {
				hasWarning = true
			}
		}
		assert.True(t, hasWarning, "Should contain KUR tenor override warning")
		m.AssertExpectations(t)
	})

	t.Run("RefinancingKPRCalculations", func(t *testing.T) {
		m := &mockPublicCalculationUsecase{}
		ctrl := controller.NewPublicCalculationController(m)

		loanCat := "KPR_REFINANCING"
		tenorOverride := 120
		refRate := "0.1000"
		refInst := "5000000.0000"
		refFees := "0.0300"
		body := controller.PublicCalculationRequest{
			CreditProductID:               "prod_123",
			Principal:                     "100000000.0000",
			LoanCategory:                  &loanCat,
			TenorOverride:                 &tenorOverride,
			RefinancingCurrentRate:        &refRate,
			RefinancingCurrentInstallment: &refInst,
			RefinancingFeesPercent:        &refFees,
		}
		var buf bytes.Buffer
		_ = json.NewEncoder(&buf).Encode(body)

		product := &aggregate.CreditProduct{
			ID:                            "prod_123",
			IsSimulation:                  true,
			CompanyID:                     "company_abc",
			InterestRate:                  "0.0800",
			InterestType:                  "DECLINING_BALANCE",
			RepaymentNumberOfInstallments: 12,
			RepaymentPeriodUnit:           "MONTH",
			DaysInYear:                    "365",
			RepaymentStructure:            "AMORTIZED",
		}

		mockSchedules := []entity.InstallmentSchedule{
			{
				InstallmentNumber:   1,
				ExpectedPrincipalAmt: "800000.0000",
				ExpectedInterestAmt:  "400000.0000",
			},
		}

		m.On("GetProduct", mock.Anything, "prod_123").Return(product, nil).Once()
		m.On("Execute", mock.Anything, "prod_123", "100000000.0000", &tenorOverride, mock.Anything, mock.Anything, "KPR_REFINANCING").Return(mockSchedules, nil).Once()

		req := httptest.NewRequest("POST", "/public/v1/calculate", &buf)
		w := httptest.NewRecorder()
		ctrl.Handle(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp map[string]interface{}
		_ = json.NewDecoder(w.Body).Decode(&resp)
		data := resp["data"].(map[string]interface{})
		refAnalysis := data["refinancing_analysis"].(map[string]interface{})
		
		assert.Equal(t, "3000000.0000", refAnalysis["upfront_fees"]) // 3% of 100,000,000
		
		currentPath := refAnalysis["current_path"].(map[string]interface{})
		// Current total payment = 5,000,000 * 120 = 600,000,000
		assert.Equal(t, "600000000.0000", currentPath["total_payment"])
		
		newPath := refAnalysis["new_path"].(map[string]interface{})
		// New total payment = 800,000 + 400,000 = 1,200,000
		assert.Equal(t, "1200000.0000", newPath["total_payment"])
		
		// Net savings = 600,000,000 - (1,200,000 + 3,000,000) = 595,800,000
		assert.Equal(t, "595800000.0000", refAnalysis["net_savings"])
		assert.True(t, refAnalysis["should_refinance"].(bool))
		
		m.AssertExpectations(t)
	})
}
