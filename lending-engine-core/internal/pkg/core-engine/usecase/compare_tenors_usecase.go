package usecase

import (
	"errors"
	"fmt"
	"github.com/crediq/core/pkg/util/decimal"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/analysis"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// --- Request / Response types ---

// CompareTenorsRequest is the input for the CompareTenors function.
type CompareTenorsRequest struct {
	// Principal is the loan principal amount (must be > 0).
	Principal float64 `json:"principal"`
	// AnnualRate is the annual interest rate as a decimal (e.g. 0.11 for 11%).
	AnnualRate float64 `json:"annual_rate"`
	// InterestType must be "FLAT" or "DECLINING_BALANCE".
	// Defaults to "DECLINING_BALANCE" if empty.
	InterestType string `json:"interest_type"`
	// Tenors is the list of tenor values (in months) to compare.
	// Each must be > 0. Maximum 20 entries.
	Tenors []int `json:"tenors"`
	// TakeHomePay is used to calculate DBR. Optional; if 0, DBR will be 0.
	TakeHomePay float64 `json:"take_home_pay"`
	// ExistingMonthlyDebt is the borrower's existing monthly debt obligations. Optional.
	ExistingMonthlyDebt float64 `json:"existing_monthly_debt"`
	// LoanCategory is used for DBR status scoring (e.g. "KPR", "KTA", "KKB").
	// Defaults to "KPR" if empty.
	LoanCategory string `json:"loan_category"`
	// RateSchedule is the tiered rate schedule. Optional.
	RateSchedule []analysis.RateScheduleItem `json:"rate_schedule,omitempty"`
}

// TenorComparisonItem is the result for a single tenor option.
type TenorComparisonItem struct {
	TenorMonths        int     `json:"tenor_months"`
	PMT                float64 `json:"pmt"`
	TotalInterest      float64 `json:"total_interest"`
	TotalPrincipal     float64 `json:"total_principal"`
	TotalPayment       float64 `json:"total_payment"`
	DBRPercent         float64 `json:"dbr_percent"`
	DBRFloatingPercent float64 `json:"dbr_floating_percent"`
	Status             string  `json:"status"`
	MainReason         string  `json:"main_reason"`
}

// CompareTenorsResult is the full response from CompareTenors.
type CompareTenorsResult struct {
	Comparisons []TenorComparisonItem `json:"comparisons"`
}

// Validation errors
var (
	ErrCompareNoTenors         = errors.New("tenors must contain at least one value")
	ErrCompareTooManyTenors    = errors.New("tenors must contain at most 20 values")
	ErrCompareInvalidPrincipal = errors.New("principal must be > 0")
	ErrCompareInvalidRate      = errors.New("annual_rate must be >= 0")
	ErrCompareInvalidTenor     = errors.New("each tenor value must be > 0")
)

// CompareTenors returns a side-by-side comparison of multiple loan tenors.
// It is fully stateless — no database access.
func CompareTenors(req CompareTenorsRequest) (*CompareTenorsResult, error) {
	if err := validateCompareTenorsRequest(req); err != nil {
		return nil, err
	}

	interestType := req.InterestType
	if interestType == "" {
		interestType = string(valueobject.InterestTypeDecliningBalance)
	}
	loanCat := req.LoanCategory
	if loanCat == "" {
		loanCat = "KPR"
	}

	comparisons := make([]TenorComparisonItem, 0, len(req.Tenors))

	for _, tenor := range req.Tenors {
		params := service.ScheduleParams{
			CompanyID:    "simulation",
			AccountID:    "simulation",
			Principal:    decimal.FromFloat(req.Principal),
			InterestRate: decimal.FromFloat(req.AnnualRate),
			InterestType: interestType,
			Installments: tenor,
			PeriodUnit:   string(valueobject.PeriodMonth),
			DaysInYear:   string(valueobject.DaysInYear365),
			StartDate:    time.Now(),
			RateSchedule: req.RateSchedule,
		}
		schedules := service.GenerateSchedules(params)

		var totalPrincipal, totalInterest float64
		var pmt float64
		for idx, s := range schedules {
			p, _ := strconv.ParseFloat(s.ExpectedPrincipalAmt, 64)
			i, _ := strconv.ParseFloat(s.ExpectedInterestAmt, 64)
			totalPrincipal += p
			totalInterest += i
			if idx == 0 {
				pmt = p + i
			}
		}

		var dbr float64
		if req.TakeHomePay > 0 {
			dbr = ((req.ExistingMonthlyDebt + pmt) / req.TakeHomePay) * 100.0
		}

		var dbrFloating float64 = dbr
		if len(schedules) > 0 && len(req.RateSchedule) > 1 {
			lastSched := schedules[len(schedules)-1]
			lp, _ := strconv.ParseFloat(lastSched.ExpectedPrincipalAmt, 64)
			li, _ := strconv.ParseFloat(lastSched.ExpectedInterestAmt, 64)
			floatingPMT := lp + li
			if req.TakeHomePay > 0 {
				dbrFloating = ((req.ExistingMonthlyDebt + floatingPMT) / req.TakeHomePay) * 100.0
			}
		}

		status, mainReason := analysis.ScoreFromDBR(dbr, loanCat)

		comparisons = append(comparisons, TenorComparisonItem{
			TenorMonths:        tenor,
			PMT:                simRound(pmt, 4),
			TotalInterest:      simRound(totalInterest, 4),
			TotalPrincipal:     simRound(totalPrincipal, 4),
			TotalPayment:       simRound(totalPrincipal+totalInterest, 4),
			DBRPercent:         simRound(dbr, 1),
			DBRFloatingPercent: simRound(dbrFloating, 1),
			Status:             status,
			MainReason:         mainReason,
		})
	}

	return &CompareTenorsResult{
		Comparisons: comparisons,
	}, nil
}

func validateCompareTenorsRequest(req CompareTenorsRequest) error {
	if req.Principal <= 0 {
		return ErrCompareInvalidPrincipal
	}
	if req.AnnualRate < 0 {
		return ErrCompareInvalidRate
	}
	if len(req.Tenors) == 0 {
		return ErrCompareNoTenors
	}
	if len(req.Tenors) > 20 {
		return fmt.Errorf("%w: got %d", ErrCompareTooManyTenors, len(req.Tenors))
	}
	for _, t := range req.Tenors {
		if t <= 0 {
			return fmt.Errorf("%w: got %d", ErrCompareInvalidTenor, t)
		}
	}
	return nil
}
