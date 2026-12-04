package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/crediq/core/pkg/util/decimal"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/usecase"
)

type PublicCalculationController struct {
	uc usecase.PublicCalculationUsecase
}

func NewPublicCalculationController(uc usecase.PublicCalculationUsecase) *PublicCalculationController {
	return &PublicCalculationController{
		uc: uc,
	}
}

type PublicCalculationRequest struct {
	CreditProductID      string                      `json:"credit_product_id"`
	Principal            string                      `json:"principal"`
	TenorOverride        *int                        `json:"tenor_override"`
	InterestRateOverride *string                     `json:"interest_rate_override"`
	RateSchedule         []analysis.RateScheduleItem `json:"rate_schedule,omitempty"`

	// Optional calculation fields
	TakeHomePay           *string `json:"take_home_pay"`
	ExistingMonthlyDebt   *string `json:"existing_monthly_debt"`
	LoanCategory          *string `json:"loan_category"`
	HousePrice            *string `json:"house_price"`
	DownPayment           *string `json:"down_payment"`
	EmploymentType        *string `json:"employment_type"`
	Age                   *int    `json:"age"`
	MaritalStatus         *string `json:"marital_status"`
	HasEmergencyFund      *bool   `json:"has_emergency_fund"`
	IncomeStability       *string `json:"income_stability"`
	DownPaymentIsExplicit *bool   `json:"down_payment_is_explicit"`
	RateIsExplicit        *bool   `json:"rate_is_explicit"`
	ReportDepth           *string `json:"report_depth"`
	Bank                  *string `json:"bank"`
	IsSyariah             *bool   `json:"is_syariah"`

	// Soft lifestyle factors — FULL depth only; PREVIEW accepts but ignores (no-op).
	// None of these ever affect PMT/DBR.
	Dependents         *int     `json:"dependents"`          // 0-4; 4 = "4 or more"
	LifeChanges        []string `json:"life_changes"`        // enum: see analysis.LifeChange* constants
	LocationPreference *string  `json:"location_preference"` // enum: JAKARTA|SURABAYA|BANDUNG|OTHER
	MoveInTimeline     *string  `json:"move_in_timeline"`    // enum: LESS_THAN_6_MONTHS|6_12_MONTHS|MORE_THAN_12_MONTHS

	// Refinancing parameters
	RefinancingCurrentRate        *string `json:"refinancing_current_rate,omitempty"`
	RefinancingCurrentInstallment *string `json:"refinancing_current_installment,omitempty"`
	RefinancingFeesPercent        *string `json:"refinancing_fees_percent,omitempty"`
}

type PublicCalculationScheduleItem struct {
	InstallmentNumber   int        `json:"installment_number"`
	StartDate           *time.Time `json:"start_date"`
	DueDate             time.Time  `json:"due_date"`
	ExpectedPrincipal   string     `json:"expected_principal"`
	ExpectedInterest    string     `json:"expected_interest"`
	ExpectedInstallment string     `json:"expected_installment"`
	RemainingPrincipal  string     `json:"remaining_principal,omitempty"`
}

type PaymentScheduleItem struct {
	RateLabel                 string `json:"rate_label"`
	DurationMonths            int    `json:"duration_months"`
	PMT                       string `json:"pmt"`
	DBRPercent                string `json:"dbr_percent"`
	InterestRate              string `json:"interest_rate"`
	InterestType              string `json:"interest_type"`
	RemainingPrincipalAtStart string `json:"remaining_principal_at_start"`
}

type PublicCalculationSummary struct {
	TotalPrincipal string `json:"total_principal"`
	TotalInterest  string `json:"total_interest"`
	TotalPayment   string `json:"total_payment"`
	PMT            string `json:"pmt,omitempty"`
	DBRPercent     string `json:"dbr_percent,omitempty"`
	Status         string `json:"status,omitempty"`
	MainReason     string `json:"main_reason,omitempty"`
	LoanCategory   string `json:"loan_category,omitempty"`
	Bank           string `json:"bank,omitempty"`
	IsSyariah      bool   `json:"is_syariah"`
}

type BreakingPointScenario struct {
	RateIncrease string `json:"rate_increase"`
	NewRate      string `json:"new_rate"`
	Note         string `json:"note,omitempty"`
}

// ReferenceScenario removed per DL-025

type RateSensitivityScenario struct {
	RateIncrease string `json:"rate_increase"`
	PMT          string `json:"pmt"`
	DBRPercent   string `json:"dbr_percent"`
	Status       string `json:"status"`
}

type IncomeShockScenario struct {
	IncomeReductionPercent string `json:"income_reduction_percent"`
	Note                   string `json:"note"`
	DBRPercent             string `json:"dbr_percent"`
	Status                 string `json:"status"`
}

type CombinedShockScenario struct {
	Note       string `json:"note"`
	PMT        string `json:"pmt"`
	DBRPercent string `json:"dbr_percent"`
	Status     string `json:"status"`
}

type PublicCalculationStressTest struct {
	BreakingPoint          *BreakingPointScenario           `json:"breaking_point,omitempty"`
	RateSensitivity        []RateSensitivityScenario        `json:"rate_sensitivity,omitempty"`
	IncomeShockScenario    *IncomeShockScenario             `json:"income_shock_scenario,omitempty"`
	CombinedShockScenario  *CombinedShockScenario           `json:"combined_shock_scenario,omitempty"`
	HouseholdShockScenario *analysis.HouseholdShockScenario `json:"household_shock_scenario,omitempty"`
	BasedOnTier            string                           `json:"based_on_tier"`
	// backward compatibility
	PMT        string `json:"pmt,omitempty"`
	DBRPercent string `json:"dbr_percent,omitempty"`
	Status     string `json:"status,omitempty"`
	BumpRate   string `json:"bump_rate,omitempty"`
}

type PublicCalculationDecisionOption struct {
	Type                string                `json:"type"`
	Label               string                `json:"label"`
	AdditionalDP        string                `json:"additional_dp,omitempty"`
	OriginalDownPayment string                `json:"original_down_payment,omitempty"`
	TargetHousePrice    string                `json:"target_house_price,omitempty"`
	NewPrincipal        string                `json:"new_principal"`
	NewMonthlyPayment   string                `json:"new_monthly_payment"`
	NewDBRPercent       string                `json:"new_dbr_percent"`
	NewStatus           string                `json:"new_status,omitempty"`
	NewTenorMonths      int                   `json:"new_tenor_months,omitempty"`
	ReduceExistingDebt  string                `json:"reduce_existing_debt,omitempty"`
	NewPaymentSchedule  []PaymentScheduleItem `json:"new_payment_schedule,omitempty"`
}

type RefinancingPathDetail struct {
	TotalInterest string `json:"total_interest"`
	TotalPayment  string `json:"total_payment"`
}

type RefinancingAnalysisResult struct {
	CurrentPath     RefinancingPathDetail `json:"current_path"`
	NewPath         RefinancingPathDetail `json:"new_path"`
	UpfrontFees     string                `json:"upfront_fees"`
	NetSavings      string                `json:"net_savings"`
	BreakEvenMonths int                   `json:"break_even_months"`
	ShouldRefinance bool                  `json:"should_refinance"`
}

type PublicCalculationResponse struct {
	Schedules           []PublicCalculationScheduleItem   `json:"schedules"`
	PaymentSchedule     []PaymentScheduleItem             `json:"payment_schedule,omitempty"`
	Summary             PublicCalculationSummary          `json:"summary"`
	StressTest          *PublicCalculationStressTest      `json:"stress_test,omitempty"`
	StressTests         []PublicCalculationStressTest     `json:"stress_tests,omitempty"`
	DecisionOptions     []PublicCalculationDecisionOption `json:"decision_options"`
	Confidence          *analysis.ConfidenceResponse      `json:"confidence,omitempty"`
	Assumptions         []string                          `json:"assumptions,omitempty"`
	AdvisoryNotes       []string                          `json:"advisory_notes,omitempty"` // FULL only, omitted when empty
	RefinancingAnalysis *RefinancingAnalysisResult        `json:"refinancing_analysis,omitempty"`
}

func (c *PublicCalculationController) Handle(w http.ResponseWriter, r *http.Request) {
	var req PublicCalculationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	if req.CreditProductID == "" || req.Principal == "" {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	// Validation: if rate_schedule is sent explicitly as an empty array []
	if req.RateSchedule != nil && len(req.RateSchedule) == 0 {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    "rate_schedule cannot be an empty array if explicitly provided",
		})
		return
	}

	loanCat := "KPR"
	if req.LoanCategory != nil && *req.LoanCategory != "" {
		loanCat = *req.LoanCategory
	}

	rateExplicit := false
	if req.RateIsExplicit != nil {
		rateExplicit = *req.RateIsExplicit
	}

	product, err := c.uc.GetProduct(r.Context(), req.CreditProductID)
	if err != nil {
		response.JSON(w, http.StatusNotFound, response.BuildErrorResponse(response.GenericResourceNotFound))
		return
	}

	if !product.IsSimulation {
		response.JSON(w, http.StatusForbidden, &response.ApiResponse{
			StatusCode: http.StatusForbidden,
			Message:    "product is not simulation-enabled",
		})
		return
	}

	// Override interest type for KTA/KKB
	if loanCat == "KTA" || loanCat == "KKB" {
		product.InterestType = "FLAT"
	} else if loanCat == "MULTIGUNA" || loanCat == "KUR" {
		product.InterestType = "DECLINING_BALANCE"
	}

	// Task A & B: Resolve rate schedule per loan_category and interest rate defaults
	if req.RateSchedule == nil {
		if req.InterestRateOverride != nil && *req.InterestRateOverride != "" {
			// Rule 2: Single-tier flat rate from override
			interestRate, _ := strconv.ParseFloat(*req.InterestRateOverride, 64)
			rateStr := strconv.FormatFloat(interestRate, 'f', 4, 64)
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           rateStr,
					DurationMonths: nil,
				},
			}
		} else if loanCat == "KTA" {
			// Rule 4: KTA default single-tier FLAT (14.5%)
			// TODO: default acuan KTA di BUSINESS_RULES.md (~10,5%-19%/tahun) -> pakai titik tengah ~14.5%
			// Ignored req.Bank lookup because bank rates are KPR-only (prevent bank KPR nyasar to KTA)
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           "0.1450",
					DurationMonths: nil,
				},
			}
		} else if loanCat == "KKB" {
			// Rule 5: KKB default single-tier FLAT (3.5%)
			// TODO: default acuan KKB di BUSINESS_RULES.md (~2,5%-4,5%/tahun) -> pakai titik tengah ~3.5%
			// Ignored req.Bank lookup because bank rates are KPR-only (prevent bank KPR nyasar to KKB)
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           "0.0350",
					DurationMonths: nil,
				},
			}
		} else if loanCat == "MULTIGUNA" {
			// Multiguna default single-tier DECLINING_BALANCE (12.0%)
			// Default acuan Multiguna: ~10%-14%/tahun -> pakai titik tengah ~12.0%
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           "0.1200",
					DurationMonths: nil,
				},
			}
		} else if loanCat == "KUR" {
			// KUR default single-tier DECLINING_BALANCE (6.0%)
			// TODO: default acuan KUR di BUSINESS_RULES.md (~6.0% disubsidi pemerintah, angka pasti perlu dikonfirmasi)
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           "0.0600",
					DurationMonths: nil,
				},
			}
		} else if loanCat == "KPR" {
			// Rule 3 & KPR Fallback: use product interest rate as single-tier
			var interestRate float64
			if product.InterestRate != "" {
				interestRate, _ = strconv.ParseFloat(product.InterestRate, 64)
			}
			if interestRate <= 0 {
				interestRate = 0.05
			}
			rateStr := strconv.FormatFloat(interestRate, 'f', 4, 64)
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           rateStr,
					DurationMonths: nil,
				},
			}
		} else {
			// Rule 6: Fallback generic "fixed 5,00% 24 bulan -> floating 11%" for other/unknown categories
			duration := 24
			req.RateSchedule = []analysis.RateScheduleItem{
				{
					Rate:           "0.0500",
					DurationMonths: &duration,
				},
				{
					Rate:           "0.1100",
					DurationMonths: nil,
				},
			}
		}
	}

	schedules, err := c.uc.Execute(r.Context(), req.CreditProductID, req.Principal, req.TenorOverride, req.InterestRateOverride, req.RateSchedule, loanCat)
	if err != nil {
		if errors.Is(err, usecase.ErrProductNotFound) {
			response.JSON(w, http.StatusNotFound, response.BuildErrorResponse(response.GenericResourceNotFound))
			return
		}
		if errors.Is(err, usecase.ErrProductNotSimulation) {
			response.JSON(w, http.StatusForbidden, &response.ApiResponse{
				StatusCode: http.StatusForbidden,
				Message:    err.Error(),
			})
			return
		}
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    err.Error(),
		})
		return
	}

	tenor := product.RepaymentNumberOfInstallments
	if req.TenorOverride != nil {
		tenor = *req.TenorOverride
	}

	principal, _ := strconv.ParseFloat(req.Principal, 64)
	interestRate, _ := strconv.ParseFloat(product.InterestRate, 64)
	if req.InterestRateOverride != nil {
		interestRate, _ = strconv.ParseFloat(*req.InterestRateOverride, 64)
	}

	var scheduleItems []PublicCalculationScheduleItem
	var totalPrincipal, totalInterest, totalPayment float64

	currentPrincipal := principal
	for _, s := range schedules {
		pVal, _ := strconv.ParseFloat(s.ExpectedPrincipalAmt, 64)
		iVal, _ := strconv.ParseFloat(s.ExpectedInterestAmt, 64)
		instVal := pVal + iVal

		totalPrincipal += pVal
		totalInterest += iVal
		totalPayment += instVal

		currentPrincipal -= pVal
		if currentPrincipal < 0.0001 {
			currentPrincipal = 0
		}

		scheduleItems = append(scheduleItems, PublicCalculationScheduleItem{
			InstallmentNumber:   s.InstallmentNumber,
			StartDate:           s.StartDate,
			DueDate:             s.DueDate,
			ExpectedPrincipal:   s.ExpectedPrincipalAmt,
			ExpectedInterest:    s.ExpectedInterestAmt,
			ExpectedInstallment: strconv.FormatFloat(instVal, 'f', 4, 64),
			RemainingPrincipal:  strconv.FormatFloat(currentPrincipal, 'f', 4, 64),
		})
	}

	// 1. Profile Request Parameter Parsing
	var thp, emd float64
	if req.TakeHomePay != nil {
		thp, _ = strconv.ParseFloat(*req.TakeHomePay, 64)
	}
	if req.ExistingMonthlyDebt != nil {
		emd, _ = strconv.ParseFloat(*req.ExistingMonthlyDebt, 64)
	}

	var hp *float64
	var dpVal float64
	if req.HousePrice != nil {
		val, _ := strconv.ParseFloat(*req.HousePrice, 64)
		hp = &val
	}
	if req.DownPayment != nil {
		val, _ := strconv.ParseFloat(*req.DownPayment, 64)
		dpVal = val
	}

	dpExplicit := false
	if req.DownPaymentIsExplicit != nil {
		dpExplicit = *req.DownPaymentIsExplicit
	}

	isTiered := len(req.RateSchedule) > 1

	bankName := ""
	if req.Bank != nil {
		bankName = *req.Bank
	}
	isSyariah := false
	if req.IsSyariah != nil {
		isSyariah = *req.IsSyariah
	}

	// Calculate payment schedule breakdown
	var paymentSchedule []PaymentScheduleItem
	if isTiered {
		paymentSchedule = buildPaymentSchedule(req.RateSchedule, scheduleItems, tenor, thp, emd, product.InterestType, principal)
	}

	// Calculate current PMT & DBR & scoring
	var pmt float64
	if len(scheduleItems) > 0 {
		p0, _ := strconv.ParseFloat(scheduleItems[0].ExpectedPrincipal, 64)
		i0, _ := strconv.ParseFloat(scheduleItems[0].ExpectedInterest, 64)
		pmt = p0 + i0
	}

	// Evaluate status and DBR at worst tier if tiered
	var dbr float64
	var status, mainReason string
	if isTiered {
		// worst-tier is the one with highest interest rate
		worstTierIdx := 0
		maxRate := -1.0
		for idx, tier := range req.RateSchedule {
			rVal, _ := strconv.ParseFloat(tier.Rate, 64)
			if rVal > maxRate {
				maxRate = rVal
				worstTierIdx = idx
			}
		}
		worstItem := paymentSchedule[worstTierIdx]
		dbr, _ = strconv.ParseFloat(worstItem.DBRPercent, 64)
		status, mainReason = analysis.ScoreFromDBR(dbr, loanCat)
	} else {
		if thp > 0 {
			dbr = ((emd + pmt) / thp) * 100.0
		}
		status, mainReason = analysis.ScoreFromDBR(dbr, loanCat)
	}

	// 2. Stress Test Calculation
	// For tiered loans: all stress calculations must be done from remaining principal
	// & remaining tenor at the START of the floating (last) tier — not full principal/tenor.
	// This is mandated by handbook STRESS_TEST.md & REVERSE_SOLVER.md.
	stressFloatingPrincipal := principal
	stressFloatingTenor := tenor
	if isTiered && len(paymentSchedule) > 0 {
		lastPS := paymentSchedule[len(paymentSchedule)-1]
		if lastPS.RemainingPrincipalAtStart != "" {
			stressFloatingPrincipal, _ = strconv.ParseFloat(lastPS.RemainingPrincipalAtStart, 64)
		}
		// remaining tenor = duration of floating tier
		stressFloatingTenor = lastPS.DurationMonths
	}

	stress1 := calculateStressTest(0.01, isTiered, thp, emd, principal, interestRate, product, tenor, req.RateSchedule, loanCat)
	stress2 := calculateStressTest(0.02, isTiered, thp, emd, principal, interestRate, product, tenor, req.RateSchedule, loanCat)
	stress3 := calculateStressTest(0.03, isTiered, thp, emd, principal, interestRate, product, tenor, req.RateSchedule, loanCat)

	// Calculate breaking point using remaining principal/tenor at floating tier start
	currentRateForSolver := interestRate
	if isTiered && len(req.RateSchedule) > 0 {
		lastIdx := len(req.RateSchedule) - 1
		currentRateForSolver, _ = strconv.ParseFloat(req.RateSchedule[lastIdx].Rate, 64)
	}
	maxIncrease, _ := service.SolveMaxRateIncrease(stressFloatingPrincipal, thp, emd, 30.0, currentRateForSolver, stressFloatingTenor, product.InterestType)
	newRateVal := currentRateForSolver + maxIncrease

	termBunga := "bunga"
	if isSyariah {
		termBunga = "margin"
	}
	var breakingPointNote string
	currentRateStr := strconv.FormatFloat(currentRateForSolver*100.0, 'f', 2, 64) + "%"
	if isTiered {
		breakingPointNote = fmt.Sprintf("Dihitung di atas periode floating (%s %s)", termBunga, currentRateStr)
	} else {
		breakingPointNote = fmt.Sprintf("Dihitung di atas %s saat ini (%s)", termBunga, currentRateStr)
	}

	breakingPoint := BreakingPointScenario{
		RateIncrease: strconv.FormatFloat(maxIncrease*100.0, 'f', 2, 64) + "%",
		NewRate:      strconv.FormatFloat(newRateVal*100.0, 'f', 2, 64) + "%",
		Note:         breakingPointNote,
	}

	// reference_scenario dihapus per DL-025 — tidak dipakai di tier manapun

	// Calculate rate sensitivity (+1%, +2%, +3%, +4%, +5%)
	stress4 := calculateStressTest(0.04, isTiered, thp, emd, principal, interestRate, product, tenor, req.RateSchedule, loanCat)
	stress5 := calculateStressTest(0.05, isTiered, thp, emd, principal, interestRate, product, tenor, req.RateSchedule, loanCat)
	rateSensitivity := []RateSensitivityScenario{
		{RateIncrease: "+1%", PMT: stress1.PMT, DBRPercent: stress1.DBRPercent, Status: stress1.Status},
		{RateIncrease: "+2%", PMT: stress2.PMT, DBRPercent: stress2.DBRPercent, Status: stress2.Status},
		{RateIncrease: "+3%", PMT: stress3.PMT, DBRPercent: stress3.DBRPercent, Status: stress3.Status},
		{RateIncrease: "+4%", PMT: stress4.PMT, DBRPercent: stress4.DBRPercent, Status: stress4.Status},
		{RateIncrease: "+5%", PMT: stress5.PMT, DBRPercent: stress5.DBRPercent, Status: stress5.Status},
	}

	// Pre-calculate worstPMT — needed for both income shock and combined shock.
	// Handbook: income shock dihitung dari tier floating, bukan tier pertama.
	worstPMT := pmt // default: tier-1 PMT for single-rate loans
	if isTiered && len(paymentSchedule) > 0 {
		worstPMT, _ = strconv.ParseFloat(paymentSchedule[len(paymentSchedule)-1].PMT, 64)
	}

	// Calculate combined shock scenario (breaking point rate + 20% income reduction)
	// Fix: use delta-PMT approach so combined DBR is always > income-only shock DBR.
	// The rate bump may be tiny (or use 2% fallback), but by anchoring on worstPMT
	// and adding the incremental PMT from the rate bump, the two scenarios always differ.
	var combinedShock *CombinedShockScenario
	if thp > 0 {
		rateIncreaseForCombined := maxIncrease
		noteMsg := ""
		rateNoun := "bunga"
		if isSyariah {
			rateNoun = "margin"
		}
		if rateIncreaseForCombined <= 0 {
			rateIncreaseForCombined = 0.02 // Fallback to +2% if already past breaking point
			noteMsg = fmt.Sprintf("Skenario terburuk jika %s naik +2.00%% sekaligus pendapatan keluarga berkurang 20%%.", rateNoun)
		} else {
			noteMsg = fmt.Sprintf("Skenario terburuk jika %s naik +%.2f%% sekaligus pendapatan keluarga berkurang 20%%.", rateNoun, rateIncreaseForCombined*100)
		}

		// Base schedule at current floating rate (no bump) — anchor for delta calculation.
		baseParams := service.ScheduleParams{
			CompanyID:          product.CompanyID,
			AccountID:          "simulation-account",
			Principal:          decimal.FromFloat(stressFloatingPrincipal),
			InterestRate:       decimal.FromFloat(currentRateForSolver),
			InterestType:       product.InterestType,
			Installments:       stressFloatingTenor,
			PeriodUnit:         product.RepaymentPeriodUnit,
			DaysInYear:         product.DaysInYear,
			RepaymentStructure: product.RepaymentStructure,
			StartDate:          time.Now(),
		}
		baseSchedules := service.GenerateSchedules(baseParams)
		basePMTAtFloating := 0.0
		if len(baseSchedules) > 0 {
			bBase, _ := strconv.ParseFloat(baseSchedules[0].ExpectedPrincipalAmt, 64)
			iBase, _ := strconv.ParseFloat(baseSchedules[0].ExpectedInterestAmt, 64)
			basePMTAtFloating = bBase + iBase
		}

		// Bumped schedule at (floating rate + rateIncreaseForCombined).
		bpParams := service.ScheduleParams{
			CompanyID:          product.CompanyID,
			AccountID:          "simulation-account",
			Principal:          decimal.FromFloat(stressFloatingPrincipal),
			InterestRate:       decimal.FromFloat(currentRateForSolver + rateIncreaseForCombined),
			InterestType:       product.InterestType,
			Installments:       stressFloatingTenor,
			PeriodUnit:         product.RepaymentPeriodUnit,
			DaysInYear:         product.DaysInYear,
			RepaymentStructure: product.RepaymentStructure,
			StartDate:          time.Now(),
		}
		bpSchedules := service.GenerateSchedules(bpParams)
		if len(bpSchedules) > 0 {
			bpP, _ := strconv.ParseFloat(bpSchedules[0].ExpectedPrincipalAmt, 64)
			bpI, _ := strconv.ParseFloat(bpSchedules[0].ExpectedInterestAmt, 64)
			bumpedPMTAtFloating := bpP + bpI

			// PMT delta from rate bump (always >= 0).
			pmtDelta := bumpedPMTAtFloating - basePMTAtFloating
			if pmtDelta < 0 {
				pmtDelta = 0
			}

			// Combined PMT = worst-case income shock PMT + incremental PMT from rate bump.
			// This guarantees combinedPMT >= worstPMT and combined DBR >= income shock DBR.
			combinedPMT := worstPMT + pmtDelta

			var combinedDBR float64
			reducedTHP := 0.8 * thp
			if reducedTHP > 0 {
				combinedDBR = ((emd + combinedPMT) / reducedTHP) * 100.0
			}
			combinedStatus, _ := analysis.ScoreFromDBR(combinedDBR, loanCat)
			combinedShock = &CombinedShockScenario{
				Note:       noteMsg,
				PMT:        strconv.FormatFloat(combinedPMT, 'f', 4, 64),
				DBRPercent: strconv.FormatFloat(combinedDBR, 'f', 1, 64),
				Status:     combinedStatus,
			}
		}
	}

	var incomeShockDBR float64
	var incomeShockStatus string
	reducedTHP := 0.8 * thp
	if reducedTHP > 0 {
		incomeShockDBR = ((emd + worstPMT) / reducedTHP) * 100.0
	}
	incomeShockStatus, _ = analysis.ScoreFromDBR(incomeShockDBR, loanCat)
	incomeShockNote := "Simulasi jika pendapatan keluarga berkurang 20% akibat penurunan penghasilan."
	incomeShockScenario := IncomeShockScenario{
		IncomeReductionPercent: "20",
		Note:                   incomeShockNote,
		DBRPercent:             strconv.FormatFloat(incomeShockDBR, 'f', 1, 64),
		Status:                 incomeShockStatus,
	}

	reportDepth := "PREVIEW"
	if req.ReportDepth != nil {
		reportDepth = *req.ReportDepth
	}

	basedOnTier := "SINGLE"
	if isTiered {
		basedOnTier = "FLOATING"
	}

	var responseStressTest *PublicCalculationStressTest
	if reportDepth == "PREVIEW" {
		// DL-025: PREVIEW gets breaking_point + income_shock_scenario (no reference_scenario, no rate_sensitivity)
		responseStressTest = &PublicCalculationStressTest{
			BreakingPoint:       &breakingPoint,
			IncomeShockScenario: &incomeShockScenario,
			BasedOnTier:         basedOnTier,
		}
	} else { // "FULL"
		// DL-025: FULL gets breaking_point + rate_sensitivity + income_shock_scenario
		responseStressTest = &PublicCalculationStressTest{
			BreakingPoint:         &breakingPoint,
			RateSensitivity:       rateSensitivity,
			IncomeShockScenario:   &incomeShockScenario,
			CombinedShockScenario: combinedShock,
			BasedOnTier:           basedOnTier,
		}
	}

	// 3. Decision Options Generation
	decisionOptions := []PublicCalculationDecisionOption{}
	if dbr > 30.0 && thp > 0 {
		targetPMT := (30.0/100.0)*thp - emd
		if targetPMT > 0 {
			if !isTiered {
				// Option a: increase_down_payment
				if hp != nil {
					maxPr := service.SolveMaxPrincipal(thp, emd, 30.0, interestRate, tenor, product.InterestType)
					if maxPr < principal && maxPr > 0 {
						additionalDP := principal - maxPr
						dpParams := service.ScheduleParams{
							CompanyID:          product.CompanyID,
							AccountID:          "simulation-account",
							Principal:          decimal.FromFloat(maxPr),
							InterestRate:       decimal.FromFloat(interestRate),
							InterestType:       product.InterestType,
							Installments:       tenor,
							PeriodUnit:         product.RepaymentPeriodUnit,
							DaysInYear:         product.DaysInYear,
							RepaymentStructure: product.RepaymentStructure,
							StartDate:          time.Now(),
						}
						dpSchedules := service.GenerateSchedules(dpParams)
						if len(dpSchedules) > 0 {
							dpp, _ := strconv.ParseFloat(dpSchedules[0].ExpectedPrincipalAmt, 64)
							dpi, _ := strconv.ParseFloat(dpSchedules[0].ExpectedInterestAmt, 64)
							newPMT := dpp + dpi
							newDBR := ((emd + newPMT) / thp) * 100.0

							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:              "increase_down_payment",
								Label:             "Tambah uang muka",
								AdditionalDP:      strconv.FormatFloat(additionalDP, 'f', 4, 64),
								NewPrincipal:      strconv.FormatFloat(maxPr, 'f', 4, 64),
								NewMonthlyPayment: strconv.FormatFloat(newPMT, 'f', 4, 64),
								NewDBRPercent:     strconv.FormatFloat(newDBR, 'f', 1, 64),
							})
						}
					}
				}

				// Option b: reduce_house_price
				if hp != nil {
					maxPr := service.SolveMaxPrincipal(thp, emd, 30.0, interestRate, tenor, product.InterestType)
					if maxPr < principal && maxPr > 0 {
						var dpRatio float64
						if dpExplicit {
							if *hp > 0 {
								dpRatio = dpVal / *hp
							}
							if dpRatio < 0.10 {
								dpRatio = 0.10 // Minimum 10% DP ratio for realistic target house price
							}
						} else {
							dpRatio = 0.20 // Default 20% DP if not explicitly provided
						}
						if dpRatio >= 1.0 || dpRatio < 0.0 {
							dpRatio = 0.20
						}
						targetHousePrice := maxPr / (1.0 - dpRatio)
						hpParams := service.ScheduleParams{
							CompanyID:          product.CompanyID,
							AccountID:          "simulation-account",
							Principal:          decimal.FromFloat(maxPr),
							InterestRate:       decimal.FromFloat(interestRate),
							InterestType:       product.InterestType,
							Installments:       tenor,
							PeriodUnit:         product.RepaymentPeriodUnit,
							DaysInYear:         product.DaysInYear,
							RepaymentStructure: product.RepaymentStructure,
							StartDate:          time.Now(),
						}
						hpSchedules := service.GenerateSchedules(hpParams)
						if len(hpSchedules) > 0 {
							hpp, _ := strconv.ParseFloat(hpSchedules[0].ExpectedPrincipalAmt, 64)
							hpi, _ := strconv.ParseFloat(hpSchedules[0].ExpectedInterestAmt, 64)
							newPMT := hpp + hpi
							newDBR := ((emd + newPMT) / thp) * 100.0

							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:              "reduce_house_price",
								Label:             "Turunkan target harga rumah",
								TargetHousePrice:  strconv.FormatFloat(targetHousePrice, 'f', 4, 64),
								NewPrincipal:      strconv.FormatFloat(maxPr, 'f', 4, 64),
								NewMonthlyPayment: strconv.FormatFloat(newPMT, 'f', 4, 64),
								NewDBRPercent:     strconv.FormatFloat(newDBR, 'f', 1, 64),
							})
						}
					}
				}

				// Option c: extend_tenor
				maxTenorAllowed := 360
				if loanCat == "KTA" || loanCat == "MULTIGUNA" || loanCat == "KUR" {
					maxTenorAllowed = 60
				} else if loanCat == "KKB" {
					maxTenorAllowed = 36
				}
				newTenor, tErr := service.SolveMaxTenor(principal, thp, emd, 30.0, interestRate, product.InterestType, maxTenorAllowed)
				if tErr == nil && newTenor > tenor {
					tParams := service.ScheduleParams{
						CompanyID:          product.CompanyID,
						AccountID:          "simulation-account",
						Principal:          decimal.FromFloat(principal),
						InterestRate:       decimal.FromFloat(interestRate),
						InterestType:       product.InterestType,
						Installments:       newTenor,
						PeriodUnit:         product.RepaymentPeriodUnit,
						DaysInYear:         product.DaysInYear,
						RepaymentStructure: product.RepaymentStructure,
						StartDate:          time.Now(),
					}
					tSchedules := service.GenerateSchedules(tParams)
					if len(tSchedules) > 0 {
						tp, _ := strconv.ParseFloat(tSchedules[0].ExpectedPrincipalAmt, 64)
						ti, _ := strconv.ParseFloat(tSchedules[0].ExpectedInterestAmt, 64)
						newPMT := tp + ti
						newDBR := ((emd + newPMT) / thp) * 100.0

						decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
							Type:              "extend_tenor",
							Label:             "Perpanjang tenor",
							NewTenorMonths:    newTenor,
							NewPrincipal:      strconv.FormatFloat(principal, 'f', 4, 64),
							NewMonthlyPayment: strconv.FormatFloat(newPMT, 'f', 4, 64),
							NewDBRPercent:     strconv.FormatFloat(newDBR, 'f', 1, 64),
						})
					}
				}

				// Option d: balanced_adjustment
				midDBR := (dbr + 30.0) / 2.0
				newTenorBal, tBalErr := service.SolveMaxTenor(principal, thp, emd, midDBR, interestRate, product.InterestType, maxTenorAllowed)
				if tBalErr == nil && newTenorBal > tenor {
					newPrBal := service.SolveMaxPrincipal(thp, emd, 30.0, interestRate, newTenorBal, product.InterestType)
					if newPrBal < principal && newPrBal > 0 {
						additionalDP := principal - newPrBal
						balParams := service.ScheduleParams{
							CompanyID:          product.CompanyID,
							AccountID:          "simulation-account",
							Principal:          decimal.FromFloat(newPrBal),
							InterestRate:       decimal.FromFloat(interestRate),
							InterestType:       product.InterestType,
							Installments:       newTenorBal,
							PeriodUnit:         product.RepaymentPeriodUnit,
							DaysInYear:         product.DaysInYear,
							RepaymentStructure: product.RepaymentStructure,
							StartDate:          time.Now(),
						}
						balSchedules := service.GenerateSchedules(balParams)
						if len(balSchedules) > 0 {
							bpVal, _ := strconv.ParseFloat(balSchedules[0].ExpectedPrincipalAmt, 64)
							biVal, _ := strconv.ParseFloat(balSchedules[0].ExpectedInterestAmt, 64)
							newPMT := bpVal + biVal
							newDBR := ((emd + newPMT) / thp) * 100.0

							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:              "balanced_adjustment",
								Label:             "Penyesuaian seimbang (DP + Tenor)",
								AdditionalDP:      strconv.FormatFloat(additionalDP, 'f', 4, 64),
								NewPrincipal:      strconv.FormatFloat(newPrBal, 'f', 4, 64),
								NewMonthlyPayment: strconv.FormatFloat(newPMT, 'f', 4, 64),
								NewDBRPercent:     strconv.FormatFloat(newDBR, 'f', 1, 64),
								NewTenorMonths:    newTenorBal,
							})
						}
					}
				}

				// Option e: reduce_existing_debt
				if emd > 0 {
					maxAllowedTotalDebt := 0.3 * thp
					maxAllowedExistingDebt := maxAllowedTotalDebt - worstPMT
					if maxAllowedExistingDebt < 0 && maxAllowedExistingDebt >= -0.01 {
						maxAllowedExistingDebt = 0
					}
					if maxAllowedExistingDebt >= 0 {
						requiredReduction := emd - maxAllowedExistingDebt
						if requiredReduction > 0 {
							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:               "reduce_existing_debt",
								Label:              "Kurangi cicilan lain",
								NewPrincipal:       strconv.FormatFloat(principal, 'f', 4, 64),
								NewMonthlyPayment:  strconv.FormatFloat(worstPMT, 'f', 4, 64),
								NewDBRPercent:      "30.0",
								ReduceExistingDebt: strconv.FormatFloat(requiredReduction, 'f', 4, 64),
							})
						}
					}
				}
			} else {
				// Tiered Solver
				startFinalTierMonth := 1
				for idx := 0; idx < len(req.RateSchedule)-1; idx++ {
					startFinalTierMonth += *req.RateSchedule[idx].DurationMonths
				}

				// Read floating PMT standard
				var floatingPMTStandard float64
				if startFinalTierMonth <= len(scheduleItems) {
					pAmt, _ := strconv.ParseFloat(scheduleItems[startFinalTierMonth-1].ExpectedPrincipal, 64)
					iAmt, _ := strconv.ParseFloat(scheduleItems[startFinalTierMonth-1].ExpectedInterest, 64)
					floatingPMTStandard = pAmt + iAmt
				}

				if floatingPMTStandard > 0 {
					ratio := targetPMT / floatingPMTStandard
					newPrincipal := principal * ratio
					if newPrincipal < principal && newPrincipal > 0 {
						// Generate the new schedule using newPrincipal
						newParams := service.ScheduleParams{
							CompanyID:          product.CompanyID,
							AccountID:          "simulation-account",
							Principal:          decimal.FromFloat(newPrincipal),
							InterestRate:       decimal.FromFloat(interestRate),
							InterestType:       product.InterestType,
							Installments:       tenor,
							PeriodUnit:         product.RepaymentPeriodUnit,
							DaysInYear:         product.DaysInYear,
							RepaymentStructure: product.RepaymentStructure,
							StartDate:          time.Now(),
							RateSchedule:       req.RateSchedule,
						}
						newSchedules := service.GenerateSchedules(newParams)
						if len(newSchedules) > 0 {
							// Map to schedule items to calculate PMT & DBR of first month
							p0, _ := strconv.ParseFloat(newSchedules[0].ExpectedPrincipalAmt, 64)
							i0, _ := strconv.ParseFloat(newSchedules[0].ExpectedInterestAmt, 64)
							newMonthlyPaymentVal := p0 + i0
							newDBRVal := ((emd + newMonthlyPaymentVal) / thp) * 100.0

							var tempItems []PublicCalculationScheduleItem
							for _, ns := range newSchedules {
								tempItems = append(tempItems, PublicCalculationScheduleItem{
									ExpectedPrincipal: ns.ExpectedPrincipalAmt,
									ExpectedInterest:  ns.ExpectedInterestAmt,
								})
							}
							newPaymentSchedule := buildPaymentSchedule(req.RateSchedule, tempItems, tenor, thp, emd, product.InterestType, newPrincipal)

							// Option a: increase_down_payment
							if hp != nil {
								additionalDP := principal - newPrincipal
								decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
									Type:               "increase_down_payment",
									Label:              "Tambah uang muka",
									AdditionalDP:       strconv.FormatFloat(additionalDP, 'f', 4, 64),
									NewPrincipal:       strconv.FormatFloat(newPrincipal, 'f', 4, 64),
									NewMonthlyPayment:  strconv.FormatFloat(newMonthlyPaymentVal, 'f', 4, 64),
									NewDBRPercent:      strconv.FormatFloat(newDBRVal, 'f', 1, 64),
									NewPaymentSchedule: newPaymentSchedule,
								})
							}

							// Option b: reduce_house_price
							if hp != nil {
								var dpRatio float64
								if dpExplicit {
									if *hp > 0 {
										dpRatio = dpVal / *hp
									}
									if dpRatio < 0.10 {
										dpRatio = 0.10 // Minimum 10% DP ratio for realistic target house price
									}
								} else {
									dpRatio = 0.20 // Default 20% DP if not explicitly provided
								}
								if dpRatio >= 1.0 || dpRatio < 0.0 {
									dpRatio = 0.20
								}
								targetHousePrice := newPrincipal / (1.0 - dpRatio)
								decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
									Type:               "reduce_house_price",
									Label:              "Turunkan target harga rumah",
									TargetHousePrice:   strconv.FormatFloat(targetHousePrice, 'f', 4, 64),
									NewPrincipal:       strconv.FormatFloat(newPrincipal, 'f', 4, 64),
									NewMonthlyPayment:  strconv.FormatFloat(newMonthlyPaymentVal, 'f', 4, 64),
									NewDBRPercent:      strconv.FormatFloat(newDBRVal, 'f', 1, 64),
									NewPaymentSchedule: newPaymentSchedule,
								})
							}
						}
					}
				}

				// Option c: extend_tenor
				maxTenorAllowed := 360
				if loanCat == "KTA" || loanCat == "MULTIGUNA" || loanCat == "KUR" {
					maxTenorAllowed = 60
				} else if loanCat == "KKB" {
					maxTenorAllowed = 36
				}
				for nt := tenor + 1; nt <= maxTenorAllowed; nt++ {
					tParams := service.ScheduleParams{
						CompanyID:          product.CompanyID,
						AccountID:          "simulation-account",
						Principal:          decimal.FromFloat(principal),
						InterestRate:       decimal.FromFloat(interestRate),
						InterestType:       product.InterestType,
						Installments:       nt,
						PeriodUnit:         product.RepaymentPeriodUnit,
						DaysInYear:         product.DaysInYear,
						RepaymentStructure: product.RepaymentStructure,
						StartDate:          time.Now(),
						RateSchedule:       req.RateSchedule,
					}
					tSchedules := service.GenerateSchedules(tParams)
					if len(tSchedules) >= startFinalTierMonth {
						pAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedPrincipalAmt, 64)
						iAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedInterestAmt, 64)
						finalPMT := pAmt + iAmt
						floatingDBR := ((emd + finalPMT) / thp) * 100.0
						if floatingDBR <= 30.0 {
							// Found valid tenor
							p0, _ := strconv.ParseFloat(tSchedules[0].ExpectedPrincipalAmt, 64)
							i0, _ := strconv.ParseFloat(tSchedules[0].ExpectedInterestAmt, 64)
							newMonthlyPaymentVal := p0 + i0
							newDBRVal := ((emd + newMonthlyPaymentVal) / thp) * 100.0

							var tempItems []PublicCalculationScheduleItem
							for _, ns := range tSchedules {
								tempItems = append(tempItems, PublicCalculationScheduleItem{
									ExpectedPrincipal: ns.ExpectedPrincipalAmt,
									ExpectedInterest:  ns.ExpectedInterestAmt,
								})
							}
							newPaymentSchedule := buildPaymentSchedule(req.RateSchedule, tempItems, nt, thp, emd, product.InterestType, principal)

							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:               "extend_tenor",
								Label:              "Perpanjang tenor",
								NewTenorMonths:     nt,
								NewPrincipal:       strconv.FormatFloat(principal, 'f', 4, 64),
								NewMonthlyPayment:  strconv.FormatFloat(newMonthlyPaymentVal, 'f', 4, 64),
								NewDBRPercent:      strconv.FormatFloat(newDBRVal, 'f', 1, 64),
								NewPaymentSchedule: newPaymentSchedule,
							})
							break
						}
					}
				}

				// Option d: balanced_adjustment (tiered)
				midDBR := (dbr + 30.0) / 2.0
				var newTenorBal int = 0
				for nt := tenor + 1; nt <= maxTenorAllowed; nt++ {
					tParams := service.ScheduleParams{
						CompanyID:          product.CompanyID,
						AccountID:          "simulation-account",
						Principal:          decimal.FromFloat(principal),
						InterestRate:       decimal.FromFloat(interestRate),
						InterestType:       product.InterestType,
						Installments:       nt,
						PeriodUnit:         product.RepaymentPeriodUnit,
						DaysInYear:         product.DaysInYear,
						RepaymentStructure: product.RepaymentStructure,
						StartDate:          time.Now(),
						RateSchedule:       req.RateSchedule,
					}
					tSchedules := service.GenerateSchedules(tParams)
					if len(tSchedules) >= startFinalTierMonth {
						pAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedPrincipalAmt, 64)
						iAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedInterestAmt, 64)
						finalPMT := pAmt + iAmt
						floatingDBR := ((emd + finalPMT) / thp) * 100.0
						if floatingDBR <= midDBR {
							newTenorBal = nt
							break
						}
					}
				}

				if newTenorBal > tenor {
					// Solve for newPrincipal at newTenorBal to reach target DBR 30.0
					tParams := service.ScheduleParams{
						CompanyID:          product.CompanyID,
						AccountID:          "simulation-account",
						Principal:          decimal.FromFloat(principal),
						InterestRate:       decimal.FromFloat(interestRate),
						InterestType:       product.InterestType,
						Installments:       newTenorBal,
						PeriodUnit:         product.RepaymentPeriodUnit,
						DaysInYear:         product.DaysInYear,
						RepaymentStructure: product.RepaymentStructure,
						StartDate:          time.Now(),
						RateSchedule:       req.RateSchedule,
					}
					tSchedules := service.GenerateSchedules(tParams)
					if len(tSchedules) >= startFinalTierMonth {
						pAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedPrincipalAmt, 64)
						iAmt, _ := strconv.ParseFloat(tSchedules[startFinalTierMonth-1].ExpectedInterestAmt, 64)
						floatingPMT := pAmt + iAmt
						if floatingPMT > 0 {
							ratio := targetPMT / floatingPMT
							newPrBal := principal * ratio
							if newPrBal < principal && newPrBal > 0 {
								// Generate the new schedule using newPrBal
								newParams := service.ScheduleParams{
									CompanyID:          product.CompanyID,
									AccountID:          "simulation-account",
									Principal:          decimal.FromFloat(newPrBal),
									InterestRate:       decimal.FromFloat(interestRate),
									InterestType:       product.InterestType,
									Installments:       newTenorBal,
									PeriodUnit:         product.RepaymentPeriodUnit,
									DaysInYear:         product.DaysInYear,
									RepaymentStructure: product.RepaymentStructure,
									StartDate:          time.Now(),
									RateSchedule:       req.RateSchedule,
								}
								newSchedules := service.GenerateSchedules(newParams)
								if len(newSchedules) > 0 {
									p0, _ := strconv.ParseFloat(newSchedules[0].ExpectedPrincipalAmt, 64)
									i0, _ := strconv.ParseFloat(newSchedules[0].ExpectedInterestAmt, 64)
									newMonthlyPaymentVal := p0 + i0
									newDBRVal := ((emd + newMonthlyPaymentVal) / thp) * 100.0

									var tempItems []PublicCalculationScheduleItem
									for _, ns := range newSchedules {
										tempItems = append(tempItems, PublicCalculationScheduleItem{
											ExpectedPrincipal: ns.ExpectedPrincipalAmt,
											ExpectedInterest:  ns.ExpectedInterestAmt,
										})
									}
									newPaymentSchedule := buildPaymentSchedule(req.RateSchedule, tempItems, newTenorBal, thp, emd, product.InterestType, newPrBal)
									additionalDP := principal - newPrBal

									decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
										Type:               "balanced_adjustment",
										Label:              "Penyesuaian seimbang (DP + Tenor)",
										AdditionalDP:       strconv.FormatFloat(additionalDP, 'f', 4, 64),
										NewPrincipal:       strconv.FormatFloat(newPrBal, 'f', 4, 64),
										NewMonthlyPayment:  strconv.FormatFloat(newMonthlyPaymentVal, 'f', 4, 64),
										NewDBRPercent:      strconv.FormatFloat(newDBRVal, 'f', 1, 64),
										NewTenorMonths:     newTenorBal,
										NewPaymentSchedule: newPaymentSchedule,
									})
								}
							}
						}
					}
				}

				// Option e: reduce_existing_debt (tiered)
				if emd > 0 {
					maxAllowedTotalDebt := 0.3 * thp
					maxAllowedExistingDebt := maxAllowedTotalDebt - floatingPMTStandard
					if maxAllowedExistingDebt < 0 && maxAllowedExistingDebt >= -0.01 {
						maxAllowedExistingDebt = 0
					}
					if maxAllowedExistingDebt >= 0 {
						requiredReduction := emd - maxAllowedExistingDebt
						if requiredReduction > 0 {
							// Map to schedule items for DBR calculation with reduced EMD
							var tempItems []PublicCalculationScheduleItem
							for _, ns := range schedules {
								tempItems = append(tempItems, PublicCalculationScheduleItem{
									ExpectedPrincipal: ns.ExpectedPrincipalAmt,
									ExpectedInterest:  ns.ExpectedInterestAmt,
								})
							}
							newPaymentSchedule := buildPaymentSchedule(req.RateSchedule, tempItems, tenor, thp, maxAllowedExistingDebt, product.InterestType, principal)

							worstPMT := pmt
							if len(paymentSchedule) > 0 {
								worstPMT, _ = strconv.ParseFloat(paymentSchedule[len(paymentSchedule)-1].PMT, 64)
							}

							decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
								Type:               "reduce_existing_debt",
								Label:              "Kurangi cicilan lain",
								NewPrincipal:       strconv.FormatFloat(principal, 'f', 4, 64),
								NewMonthlyPayment:  strconv.FormatFloat(worstPMT, 'f', 4, 64),
								NewDBRPercent:      "30.0",
								ReduceExistingDebt: strconv.FormatFloat(requiredReduction, 'f', 4, 64),
								NewPaymentSchedule: newPaymentSchedule,
							})
						}
					}
				}
			}
		}
	}

	// 3e. Zero Down Payment Option (DL-026 / DL-047)
	// Conditions: loan_category IN ["KPR", "KKB"] AND down_payment_is_explicit == true AND down_payment > 0 AND (house_price - down_payment) == principal
	if (loanCat == "KPR" || loanCat == "KKB") && dpExplicit && dpVal > 0 && thp > 0 && hp != nil && *hp > 0 && dbr > 30.0 {
		housePrice := *hp
		if math.Abs((housePrice-dpVal)-principal) < 0.01 {
			newPrincipalZeroDP := housePrice
			zeroDPParams := service.ScheduleParams{
				CompanyID:          product.CompanyID,
				AccountID:          "simulation-account",
				Principal:          decimal.FromFloat(newPrincipalZeroDP),
				InterestRate:       decimal.FromFloat(interestRate),
				InterestType:       product.InterestType,
				Installments:       tenor,
				PeriodUnit:         product.RepaymentPeriodUnit,
				DaysInYear:         product.DaysInYear,
				RepaymentStructure: product.RepaymentStructure,
				StartDate:          time.Now(),
			}
			zeroDPSchedules := service.GenerateSchedules(zeroDPParams)
			if len(zeroDPSchedules) > 0 {
				zpP, _ := strconv.ParseFloat(zeroDPSchedules[0].ExpectedPrincipalAmt, 64)
				zpI, _ := strconv.ParseFloat(zeroDPSchedules[0].ExpectedInterestAmt, 64)
				zeroDPPMT := zpP + zpI

				var zeroDPPaymentSchedule []PaymentScheduleItem
				if isTiered {
					var tempZeroDPItems []PublicCalculationScheduleItem
					for _, s := range zeroDPSchedules {
						tempZeroDPItems = append(tempZeroDPItems, PublicCalculationScheduleItem{
							ExpectedPrincipal: s.ExpectedPrincipalAmt,
							ExpectedInterest:  s.ExpectedInterestAmt,
						})
					}
					zeroDPPaymentSchedule = buildPaymentSchedule(req.RateSchedule, tempZeroDPItems, tenor, thp, emd, product.InterestType, newPrincipalZeroDP)
					if len(zeroDPPaymentSchedule) > 0 {
						worstZeroPMT, _ := strconv.ParseFloat(zeroDPPaymentSchedule[len(zeroDPPaymentSchedule)-1].PMT, 64)
						zeroDPPMT = worstZeroPMT
					}
				}
				zeroDPDBR := ((emd + zeroDPPMT) / thp) * 100.0
				zeroDPStatus, _ := analysis.ScoreFromDBR(zeroDPDBR, loanCat)

				decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
					Type:                "zero_down_payment",
					Label:               "Tanpa uang muka (DP 0%)",
					OriginalDownPayment: strconv.FormatFloat(dpVal, 'f', 4, 64),
					NewPrincipal:        strconv.FormatFloat(newPrincipalZeroDP, 'f', 4, 64),
					NewMonthlyPayment:   strconv.FormatFloat(zeroDPPMT, 'f', 4, 64),
					NewDBRPercent:       strconv.FormatFloat(zeroDPDBR, 'f', 1, 64),
					NewStatus:           zeroDPStatus,
					NewPaymentSchedule:  zeroDPPaymentSchedule,
				})
			}
		}
	}

	// 3f. Rent Until DP Ready Option (DL-050 / Strategic Rent-First Decision)
	if (loanCat == "KPR" || loanCat == "KPR_SYARIAH" || loanCat == "PROPERTI") && dbr > 30.0 && thp > 0 {
		estimatedRent := math.Min(0.20*thp, 2500000)
		rentDBR := ((emd + estimatedRent) / thp) * 100.0
		rentStatus, _ := analysis.ScoreFromDBR(rentDBR, loanCat)

		decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
			Type:              "rent_until_dp_ready",
			Label:             "Sewa rumah dulu sambil tabung DP",
			NewPrincipal:      "0.0000",
			NewMonthlyPayment: strconv.FormatFloat(estimatedRent, 'f', 4, 64),
			NewDBRPercent:     strconv.FormatFloat(rentDBR, 'f', 1, 64),
			NewStatus:         rentStatus,
		})
	}

	// 3g. Positive Tailored Options for AMAN status (dbr <= 30.0)
	if dbr <= 30.0 && thp > 0 {
		shorterTenor := tenor - 60
		if shorterTenor < 60 {
			shorterTenor = 60
		}
		if shorterTenor < tenor {
			shortParams := service.ScheduleParams{
				CompanyID:          product.CompanyID,
				AccountID:          "simulation-account",
				Principal:          decimal.FromFloat(principal),
				InterestRate:       decimal.FromFloat(interestRate),
				InterestType:       product.InterestType,
				Installments:       shorterTenor,
				PeriodUnit:         product.RepaymentPeriodUnit,
				DaysInYear:         product.DaysInYear,
				RepaymentStructure: product.RepaymentStructure,
				StartDate:          time.Now(),
			}
			shortSchedules := service.GenerateSchedules(shortParams)
			if len(shortSchedules) > 0 {
				sp, _ := strconv.ParseFloat(shortSchedules[0].ExpectedPrincipalAmt, 64)
				si, _ := strconv.ParseFloat(shortSchedules[0].ExpectedInterestAmt, 64)
				shortPMT := sp + si
				shortDBR := ((emd + shortPMT) / thp) * 100.0
				shortStatus, _ := analysis.ScoreFromDBR(shortDBR, loanCat)
				if shortDBR <= 35.0 {
					decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
						Type:              "shorten_tenor",
						Label:             fmt.Sprintf("Singkatkan tenor ke %d tahun (Hemat Bunga)", shorterTenor/12),
						NewPrincipal:      strconv.FormatFloat(principal, 'f', 4, 64),
						NewMonthlyPayment: strconv.FormatFloat(shortPMT, 'f', 4, 64),
						NewDBRPercent:     strconv.FormatFloat(shortDBR, 'f', 1, 64),
						NewStatus:         shortStatus,
					})
				}
			}
		}

		decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
			Type:              "invest_surplus",
			Label:             "Alokasi surplus arus kas ke investasi liquid",
			NewPrincipal:      strconv.FormatFloat(principal, 'f', 4, 64),
			NewMonthlyPayment: strconv.FormatFloat(pmt, 'f', 4, 64),
			NewDBRPercent:     strconv.FormatFloat(dbr, 'f', 1, 64),
			NewStatus:         status,
		})

		decisionOptions = append(decisionOptions, PublicCalculationDecisionOption{
			Type:              "long_fixed_rate",
			Label:             "Kunci promo fixed rate 5-10 tahun (Stabilitas Maksimal)",
			NewPrincipal:      strconv.FormatFloat(principal, 'f', 4, 64),
			NewMonthlyPayment: strconv.FormatFloat(pmt, 'f', 4, 64),
			NewDBRPercent:     strconv.FormatFloat(dbr, 'f', 1, 64),
			NewStatus:         status,
		})
	}

	// 4. Confidence & Assumptions — build SoftFactors from request
	empType := ""
	if req.EmploymentType != nil {
		empType = *req.EmploymentType
	}
	marital := ""
	if req.MaritalStatus != nil {
		marital = *req.MaritalStatus
	}
	incStab := ""
	if req.IncomeStability != nil {
		incStab = *req.IncomeStability
	}

	// Collect soft factors from request
	softLocPref := ""
	if req.LocationPreference != nil {
		softLocPref = *req.LocationPreference
	}
	softMoveIn := ""
	if req.MoveInTimeline != nil {
		softMoveIn = *req.MoveInTimeline
	}
	soft := analysis.SoftFactors{
		Dependents:         req.Dependents,
		LifeChanges:        req.LifeChanges,
		LocationPreference: softLocPref,
		MoveInTimeline:     softMoveIn,
	}

	confidence := analysis.CalculateConfidence(
		empType,
		req.Age,
		marital,
		req.HasEmergencyFund,
		incStab,
		dpExplicit,
		rateExplicit,
		soft,
		reportDepth,
	)

	assumptions := analysis.CalculateAssumptions(
		loanCat,
		dpExplicit,
		rateExplicit,
		req.RateSchedule,
		bankName,
		isSyariah,
		soft,
	)

	if req.TenorOverride != nil {
		to := *req.TenorOverride
		if loanCat == "KTA" && to > 60 {
			assumptions = append(assumptions, "Tenor yang diminta melebihi tenor umum produk KTA (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta")
		} else if loanCat == "MULTIGUNA" && to > 60 {
			assumptions = append(assumptions, "Tenor yang diminta melebihi tenor umum produk Multiguna (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta")
		} else if loanCat == "KUR" && to > 60 {
			assumptions = append(assumptions, "Tenor yang diminta melebihi tenor umum produk KUR (maks 5 tahun), estimasi tetap dihitung sesuai tenor yang diminta")
		} else if loanCat == "KKB" && to > 36 {
			assumptions = append(assumptions, "Tenor yang diminta melebihi tenor umum produk KKB (maks 3 tahun), estimasi tetap dihitung sesuai tenor yang diminta")
		} else if loanCat == "KPR" && to > 360 {
			assumptions = append(assumptions, "Tenor yang diminta melebihi tenor umum produk KPR (maks 30 tahun), estimasi tetap dihitung sesuai tenor yang diminta")
		}
	}

	// 5. household_shock_scenario + advisory_notes (FULL only)
	var advisoryNotes []string
	if reportDepth == "FULL" {
		hhShock := analysis.CalculateHouseholdShock(thp, emd, worstPMT, loanCat, soft, marital)
		if hhShock != nil {
			// Ensure responseStressTest is non-nil before assigning the household shock.
			// It may be nil when DBR is too high and no rate-bump stress tests were
			// generated, which previously caused the scenario to be silently dropped.
			if responseStressTest == nil {
				responseStressTest = &PublicCalculationStressTest{}
			}
			responseStressTest.HouseholdShockScenario = hhShock
		}
		advisoryNotes = analysis.GenerateAdvisoryNotes(req.HasEmergencyFund, soft, empType, incStab, req.Age, status, marital)
	}

	var refinancingAnalysis *RefinancingAnalysisResult
	if loanCat == "KPR_REFINANCING" {
		currentRate := 0.1100
		if req.RefinancingCurrentRate != nil && *req.RefinancingCurrentRate != "" {
			if rVal, err := strconv.ParseFloat(*req.RefinancingCurrentRate, 64); err == nil {
				currentRate = rVal
			}
		}

		var currentInstallment float64
		if req.RefinancingCurrentInstallment != nil && *req.RefinancingCurrentInstallment != "" {
			if iVal, err := strconv.ParseFloat(*req.RefinancingCurrentInstallment, 64); err == nil {
				currentInstallment = iVal
			}
		}

		if currentInstallment <= 0 {
			monthlyRate := currentRate / 12.0
			if monthlyRate > 0 {
				pow := math.Pow(1.0+monthlyRate, float64(tenor))
				currentInstallment = principal * (monthlyRate * pow) / (pow - 1.0)
			} else {
				currentInstallment = principal / float64(tenor)
			}
		}

		currentTotalPayment := currentInstallment * float64(tenor)
		currentTotalInterest := currentTotalPayment - principal

		newTotalPayment := totalPayment
		newTotalInterest := totalInterest

		feesPercent := 0.0200
		if req.RefinancingFeesPercent != nil && *req.RefinancingFeesPercent != "" {
			if fVal, err := strconv.ParseFloat(*req.RefinancingFeesPercent, 64); err == nil {
				feesPercent = fVal
			}
		}
		upfrontFees := principal * feesPercent
		netSavings := currentTotalPayment - (newTotalPayment + upfrontFees)

		immediateMonthlySavings := currentInstallment - pmt
		breakEvenMonths := 0
		if immediateMonthlySavings > 0 {
			breakEvenMonths = int(math.Ceil(upfrontFees / immediateMonthlySavings))
		}

		refinancingAnalysis = &RefinancingAnalysisResult{
			CurrentPath: RefinancingPathDetail{
				TotalInterest: strconv.FormatFloat(currentTotalInterest, 'f', 4, 64),
				TotalPayment:  strconv.FormatFloat(currentTotalPayment, 'f', 4, 64),
			},
			NewPath: RefinancingPathDetail{
				TotalInterest: strconv.FormatFloat(newTotalInterest, 'f', 4, 64),
				TotalPayment:  strconv.FormatFloat(newTotalPayment, 'f', 4, 64),
			},
			UpfrontFees:     strconv.FormatFloat(upfrontFees, 'f', 4, 64),
			NetSavings:      strconv.FormatFloat(netSavings, 'f', 4, 64),
			BreakEvenMonths: breakEvenMonths,
			ShouldRefinance: netSavings > 0,
		}
	}

	res := PublicCalculationResponse{
		Schedules:       scheduleItems,
		PaymentSchedule: paymentSchedule,
		Summary: PublicCalculationSummary{
			TotalPrincipal: strconv.FormatFloat(totalPrincipal, 'f', 4, 64),
			TotalInterest:  strconv.FormatFloat(totalInterest, 'f', 4, 64),
			TotalPayment:   strconv.FormatFloat(totalPayment, 'f', 4, 64),
			PMT:            strconv.FormatFloat(pmt, 'f', 4, 64),
			DBRPercent:     strconv.FormatFloat(dbr, 'f', 1, 64),
			Status:         status,
			MainReason:     mainReason,
			LoanCategory:   loanCat,
			Bank:           bankName,
			IsSyariah:      isSyariah,
		},
		StressTest:          responseStressTest,
		StressTests:         nil,
		DecisionOptions:     decisionOptions,
		Confidence:          &confidence,
		Assumptions:         assumptions,
		AdvisoryNotes:       advisoryNotes,
		RefinancingAnalysis: refinancingAnalysis,
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, res))
}

func validateRateSchedule(schedule []analysis.RateScheduleItem, tenor int) error {
	if len(schedule) == 0 {
		return errors.New("rate_schedule cannot be empty")
	}
	totalDuration := 0
	for i, tier := range schedule {
		rateVal, err := strconv.ParseFloat(tier.Rate, 64)
		if err != nil || rateVal < 0 {
			return errors.New("invalid interest rate in rate_schedule")
		}

		if i == len(schedule)-1 {
			if tier.DurationMonths != nil {
				return errors.New("the final tier in rate_schedule must have duration_months set to null")
			}
		} else {
			if tier.DurationMonths == nil {
				return errors.New("all non-final tiers in rate_schedule must have duration_months set")
			}
			if *tier.DurationMonths <= 0 {
				return errors.New("duration_months in rate_schedule must be greater than 0")
			}
			totalDuration += *tier.DurationMonths
		}
	}
	if totalDuration >= tenor {
		return errors.New("total duration of fixed rate tiers must be strictly less than total tenor")
	}
	return nil
}

func buildPaymentSchedule(
	rateSchedule []analysis.RateScheduleItem,
	schedules []PublicCalculationScheduleItem,
	tenor int,
	thp float64,
	emd float64,
	interestType string,
	principal float64,
) []PaymentScheduleItem {
	if len(rateSchedule) == 0 {
		return nil
	}
	var paymentSchedule []PaymentScheduleItem
	currentStart := 1
	for i, tier := range rateSchedule {
		pmtVal := 0.0
		if currentStart <= len(schedules) {
			pAmt, _ := strconv.ParseFloat(schedules[currentStart-1].ExpectedPrincipal, 64)
			iAmt, _ := strconv.ParseFloat(schedules[currentStart-1].ExpectedInterest, 64)
			pmtVal = pAmt + iAmt
		}

		duration := tenor - currentStart + 1
		if tier.DurationMonths != nil {
			duration = *tier.DurationMonths
		}

		dbrVal := 0.0
		if thp > 0 {
			dbrVal = ((emd + pmtVal) / thp) * 100.0
		}

		rateLabel := fmt.Sprintf("Tier %d", i+1)
		if tier.DurationMonths != nil {
			rateLabel = fmt.Sprintf("Fixed %d Bulan", *tier.DurationMonths)
		} else {
			rateLabel = "Floating"
		}

		rateVal, _ := strconv.ParseFloat(tier.Rate, 64)
		interestRatePct := strconv.FormatFloat(rateVal*100.0, 'f', -1, 64) + "%"

		remainingPrincipal := principal
		for m := 0; m < currentStart-1 && m < len(schedules); m++ {
			pPaid, _ := strconv.ParseFloat(schedules[m].ExpectedPrincipal, 64)
			remainingPrincipal -= pPaid
		}

		paymentSchedule = append(paymentSchedule, PaymentScheduleItem{
			RateLabel:                 rateLabel,
			DurationMonths:            duration,
			PMT:                       strconv.FormatFloat(pmtVal, 'f', 4, 64),
			DBRPercent:                strconv.FormatFloat(dbrVal, 'f', 1, 64),
			InterestRate:              interestRatePct,
			InterestType:              interestType,
			RemainingPrincipalAtStart: strconv.FormatFloat(remainingPrincipal, 'f', 4, 64),
		})

		if tier.DurationMonths != nil {
			currentStart += *tier.DurationMonths
		}
	}
	return paymentSchedule
}

// HandleSimulateExtraPayment handles POST /public/v1/simulate-extra-payment.
// It is a pure stateless computation: no DB access, no account IDs.
func (c *PublicCalculationController) HandleSimulateExtraPayment(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Principal     string `json:"principal"`
		Tenor         int    `json:"tenor"`
		AnnualRate    string `json:"annual_rate"`
		InterestType  string `json:"interest_type"`
		ExtraPayments []struct {
			AtMonth int    `json:"at_month"`
			Amount  string `json:"amount"`
		} `json:"extra_payments"`
		Strategy string `json:"strategy"`
	}

	var body requestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	principal, err := strconv.ParseFloat(body.Principal, 64)
	if err != nil || principal <= 0 {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    "principal must be a valid positive number",
		})
		return
	}

	annualRate, err := strconv.ParseFloat(body.AnnualRate, 64)
	if err != nil || annualRate < 0 {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    "annual_rate must be a valid non-negative number",
		})
		return
	}

	extraPayments := make([]usecase.ExtraPaymentItem, 0, len(body.ExtraPayments))
	for _, ep := range body.ExtraPayments {
		amt, err := strconv.ParseFloat(ep.Amount, 64)
		if err != nil || amt <= 0 {
			code := "VALIDATION_ERROR"
			response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
				StatusCode: http.StatusBadRequest,
				ErrorCode:  &code,
				Message:    fmt.Sprintf("extra_payment amount at month %d must be a valid positive number", ep.AtMonth),
			})
			return
		}
		extraPayments = append(extraPayments, usecase.ExtraPaymentItem{
			AtMonth: ep.AtMonth,
			Amount:  amt,
		})
	}

	req := usecase.SimulateExtraPaymentRequest{
		Principal:     principal,
		Tenor:         body.Tenor,
		AnnualRate:    annualRate,
		InterestType:  body.InterestType,
		ExtraPayments: extraPayments,
		Strategy:      body.Strategy,
	}

	result, err := usecase.SimulateExtraPayment(req)
	if err != nil {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    err.Error(),
		})
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, result))
}

// HandleCompareTenors handles POST /public/v1/compare-tenors.
// It is a pure stateless computation: no DB access, no account IDs.
func (c *PublicCalculationController) HandleCompareTenors(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Principal           string                      `json:"principal"`
		AnnualRate          string                      `json:"annual_rate"`
		InterestType        string                      `json:"interest_type"`
		Tenors              []int                       `json:"tenors"`
		TakeHomePay         string                      `json:"take_home_pay"`
		ExistingMonthlyDebt string                      `json:"existing_monthly_debt"`
		LoanCategory        string                      `json:"loan_category"`
		RateSchedule        []analysis.RateScheduleItem `json:"rate_schedule"`
	}

	var body requestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
		return
	}

	principal, err := strconv.ParseFloat(body.Principal, 64)
	if err != nil || principal <= 0 {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    "principal must be a valid positive number",
		})
		return
	}

	annualRate, err := strconv.ParseFloat(body.AnnualRate, 64)
	if err != nil || annualRate < 0 {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    "annual_rate must be a valid non-negative number",
		})
		return
	}

	var thp, emd float64
	if body.TakeHomePay != "" {
		thp, _ = strconv.ParseFloat(body.TakeHomePay, 64)
	}
	if body.ExistingMonthlyDebt != "" {
		emd, _ = strconv.ParseFloat(body.ExistingMonthlyDebt, 64)
	}

	req := usecase.CompareTenorsRequest{
		Principal:           principal,
		AnnualRate:          annualRate,
		InterestType:        body.InterestType,
		Tenors:              body.Tenors,
		TakeHomePay:         thp,
		ExistingMonthlyDebt: emd,
		LoanCategory:        body.LoanCategory,
		RateSchedule:        body.RateSchedule,
	}

	result, err := usecase.CompareTenors(req)
	if err != nil {
		code := "VALIDATION_ERROR"
		response.JSON(w, http.StatusBadRequest, &response.ApiResponse{
			StatusCode: http.StatusBadRequest,
			ErrorCode:  &code,
			Message:    err.Error(),
		})
		return
	}

	response.JSON(w, http.StatusOK, response.BuildSuccessResponseWithData(response.Ok, result))
}

func calculateStressTest(
	bumpRate float64,
	isTiered bool,
	thp float64,
	emd float64,
	principal float64,
	interestRate float64,
	product *aggregate.CreditProduct,
	tenor int,
	rateSchedule []analysis.RateScheduleItem,
	loanCat string,
) PublicCalculationStressTest {
	var bumpedPMT, bumpedDBR float64
	var basedOnTier string

	if !isTiered {
		basedOnTier = "SINGLE"
	} else {
		basedOnTier = "FLOATING"
	}

	var baseRate float64
	if isTiered && len(rateSchedule) > 0 {
		lastIdx := len(rateSchedule) - 1
		baseRate, _ = strconv.ParseFloat(rateSchedule[lastIdx].Rate, 64)
	} else {
		baseRate = interestRate
	}

	bumpedParams := service.ScheduleParams{
		CompanyID:          product.CompanyID,
		AccountID:          "simulation-account",
		Principal:          decimal.FromFloat(principal),
		InterestRate:       decimal.FromFloat(baseRate + bumpRate),
		InterestType:       product.InterestType,
		Installments:       tenor,
		PeriodUnit:         product.RepaymentPeriodUnit,
		DaysInYear:         product.DaysInYear,
		RepaymentStructure: product.RepaymentStructure,
		StartDate:          time.Now(),
	}
	bumpedSchedules := service.GenerateSchedules(bumpedParams)
	if len(bumpedSchedules) > 0 {
		bp, _ := strconv.ParseFloat(bumpedSchedules[0].ExpectedPrincipalAmt, 64)
		bi, _ := strconv.ParseFloat(bumpedSchedules[0].ExpectedInterestAmt, 64)
		bumpedPMT = bp + bi
		if thp > 0 {
			bumpedDBR = ((emd + bumpedPMT) / thp) * 100.0
		}
	}

	bumpedStatus, _ := analysis.ScoreFromDBR(bumpedDBR, loanCat)
	bumpRateStr := "+" + strconv.FormatFloat(bumpRate*100.0, 'f', 2, 64) + "%"

	return PublicCalculationStressTest{
		PMT:         strconv.FormatFloat(bumpedPMT, 'f', 4, 64),
		DBRPercent:  strconv.FormatFloat(bumpedDBR, 'f', 1, 64),
		Status:      bumpedStatus,
		BumpRate:    bumpRateStr,
		BasedOnTier: basedOnTier,
	}
}
