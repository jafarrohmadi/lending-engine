package usecase

import (
	"errors"
	"fmt"
	"github.com/crediq/core/pkg/util/decimal"
	"math"
	"strconv"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
)

// ExtraPaymentItem represents a single lump-sum extra principal payment at a specific month.
type ExtraPaymentItem struct {
	// AtMonth is the installment number (1-indexed) after which the extra payment is applied.
	AtMonth int     `json:"at_month"`
	Amount  float64 `json:"amount"`
}

// SimulateExtraPaymentRequest is the input for the SimulateExtraPayment function.
type SimulateExtraPaymentRequest struct {
	// Principal is the original loan principal (must be > 0).
	Principal float64 `json:"principal"`
	// Tenor is the original loan tenor in months (must be > 0).
	Tenor int `json:"tenor"`
	// AnnualRate is the annual interest rate as a decimal (e.g. 0.11 for 11%).
	AnnualRate float64 `json:"annual_rate"`
	// InterestType must be "FLAT" or "DECLINING_BALANCE".
	InterestType string `json:"interest_type"`
	// ExtraPayments is the ordered list of extra principal payments.
	ExtraPayments []ExtraPaymentItem `json:"extra_payments"`
	// Strategy determines what happens after an extra payment:
	//   "reduce_tenor"       – PMT stays the same; loan ends early.
	//   "reduce_installment" – Re-amortize remaining balance over remaining tenor; PMT shrinks.
	Strategy string `json:"strategy"`
}

// SimScheduleRow is one row in the simulated amortization table.
type SimScheduleRow struct {
	InstallmentNumber int     `json:"installment_number"`
	OpeningBalance    float64 `json:"opening_balance"`
	PrincipalPayment  float64 `json:"principal_payment"`
	InterestPayment   float64 `json:"interest_payment"`
	ExtraPayment      float64 `json:"extra_payment,omitempty"`
	ClosingBalance    float64 `json:"closing_balance"`
	TotalCashOut      float64 `json:"total_cash_out"`
}

// ExtraPaymentEvent records the balance state around each extra payment.
type ExtraPaymentEvent struct {
	AtMonth           int     `json:"at_month"`
	Amount            float64 `json:"amount"`
	OutstandingBefore float64 `json:"outstanding_before"`
	OutstandingAfter  float64 `json:"outstanding_after"`
}

// LoanSummary summarises a loan scenario's totals.
type LoanSummary struct {
	TotalPrincipal         float64 `json:"total_principal"`
	TotalInterest          float64 `json:"total_interest"`
	TotalPayment           float64 `json:"total_payment"`
	FinalInstallmentNumber int     `json:"final_installment_number"`
}

// SimulatedLoanSummary extends LoanSummary with savings fields.
type SimulatedLoanSummary struct {
	LoanSummary
	InterestSaved float64 `json:"interest_saved"`
	MonthsSaved   int     `json:"months_saved"`
}

// SimulateExtraPaymentResult is the full response from SimulateExtraPayment.
type SimulateExtraPaymentResult struct {
	Original           LoanSummary          `json:"original"`
	Simulated          SimulatedLoanSummary `json:"simulated"`
	Schedules          []SimScheduleRow     `json:"schedules"`
	ExtraPaymentEvents []ExtraPaymentEvent  `json:"extra_payment_events"`
}

// Validation errors
var (
	ErrSimInvalidPrincipal   = errors.New("principal must be > 0")
	ErrSimInvalidTenor       = errors.New("tenor must be > 0")
	ErrSimInvalidRate        = errors.New("annual_rate must be >= 0")
	ErrSimInvalidStrategy    = errors.New("strategy must be 'reduce_tenor' or 'reduce_installment'")
	ErrSimInvalidAtMonth     = errors.New("extra_payment at_month must be between 1 and tenor")
	ErrSimInvalidExtraAmount = errors.New("extra_payment amount must be > 0")
)

const (
	StrategyReduceTenor       = "reduce_tenor"
	StrategyReduceInstallment = "reduce_installment"
)

// SimulateExtraPayment is the pure-computation entry point.
// No database access — fully stateless.
func SimulateExtraPayment(req SimulateExtraPaymentRequest) (*SimulateExtraPaymentResult, error) {
	if err := validateSimExtraPaymentRequest(req); err != nil {
		return nil, err
	}

	// Normalise interest type
	interestType := req.InterestType
	if interestType == "" {
		interestType = string(valueobject.InterestTypeDecliningBalance)
	}

	pr := annualToPeriodRate(req.AnnualRate)
	daysInYear := 365.0

	// --- Step 1: original (no extra payments) schedule ---
	origParams := service.ScheduleParams{
		CompanyID:    "simulation",
		AccountID:    "simulation",
		Principal:    decimal.FromFloat(req.Principal),
		InterestRate: decimal.FromFloat(req.AnnualRate),
		InterestType: interestType,
		Installments: req.Tenor,
		PeriodUnit:   string(valueobject.PeriodMonth),
		DaysInYear:   string(valueobject.DaysInYear365),
		StartDate:    time.Now(),
	}
	origSchedules := service.GenerateSchedules(origParams)

	var origTotalInterest, origTotalPrincipal float64
	for _, s := range origSchedules {
		p, _ := strconv.ParseFloat(s.ExpectedPrincipalAmt, 64)
		i, _ := strconv.ParseFloat(s.ExpectedInterestAmt, 64)
		origTotalPrincipal += p
		origTotalInterest += i
	}
	original := LoanSummary{
		TotalPrincipal:         simRound(origTotalPrincipal, 4),
		TotalInterest:          simRound(origTotalInterest, 4),
		TotalPayment:           simRound(origTotalPrincipal+origTotalInterest, 4),
		FinalInstallmentNumber: len(origSchedules),
	}

	// Build lookup map: installment number → extra payment amount
	extraByMonth := make(map[int]float64, len(req.ExtraPayments))
	for _, ep := range req.ExtraPayments {
		extraByMonth[ep.AtMonth] += ep.Amount
	}

	// Avoid capturing origSchedules in inner func — unused in reduce_installment
	_ = origSchedules

	// --- Step 2: simulate with extra payments ---
	var (
		rows              []SimScheduleRow
		events            []ExtraPaymentEvent
		simTotalInterest  float64
		simTotalPrincipal float64
		simTotalCashOut   float64
	)

	switch req.Strategy {
	case StrategyReduceTenor:
		rows, events, simTotalPrincipal, simTotalInterest, simTotalCashOut =
			simReduceTenor(req.Principal, pr, interestType, req.Tenor, daysInYear, extraByMonth)

	case StrategyReduceInstallment:
		rows, events, simTotalPrincipal, simTotalInterest, simTotalCashOut =
			simReduceInstallment(req.Principal, pr, interestType, req.Tenor, daysInYear, extraByMonth)
	}

	interestSaved := original.TotalInterest - simTotalInterest
	if interestSaved < 0 {
		interestSaved = 0
	}
	monthsSaved := original.FinalInstallmentNumber - len(rows)
	if monthsSaved < 0 {
		monthsSaved = 0
	}

	return &SimulateExtraPaymentResult{
		Original: original,
		Simulated: SimulatedLoanSummary{
			LoanSummary: LoanSummary{
				TotalPrincipal:         simRound(simTotalPrincipal, 4),
				TotalInterest:          simRound(simTotalInterest, 4),
				TotalPayment:           simRound(simTotalCashOut, 4),
				FinalInstallmentNumber: len(rows),
			},
			InterestSaved: simRound(interestSaved, 4),
			MonthsSaved:   monthsSaved,
		},
		Schedules:          rows,
		ExtraPaymentEvents: events,
	}, nil
}

// simReduceTenor — PMT is fixed; extra payments reduce balance so loan ends early.
func simReduceTenor(
	principal, pr float64,
	interestType string,
	tenor int,
	daysInYear float64,
	extraByMonth map[int]float64,
) (rows []SimScheduleRow, events []ExtraPaymentEvent, totalPrincipal, totalInterest, totalCashOut float64) {
	origPMT := simComputePMT(principal, pr, tenor, interestType)
	outstanding := principal

	// Safety limit: never iterate more than 2× tenor
	for installNum := 1; installNum <= tenor*2 && outstanding > 0.0001; installNum++ {
		openBalance := outstanding

		interestPayment := outstanding * pr
		principalPayment := origPMT - interestPayment
		if interestType == string(valueobject.InterestTypeFlat) {
			// For flat loans, interest per period is constant (full-principal based)
			interestPayment = principal * pr
			principalPayment = principal / float64(tenor)
		}
		if principalPayment < 0 {
			principalPayment = 0
		}
		// Last-installment rounding guard
		if principalPayment > outstanding {
			principalPayment = outstanding
		}

		outstanding -= principalPayment
		totalPrincipal += principalPayment
		totalInterest += interestPayment
		cashOut := principalPayment + interestPayment
		totalCashOut += cashOut

		extraAmt := extraByMonth[installNum]
		if extraAmt > 0 && outstanding > 0.0001 {
			outstandingBefore := outstanding
			if extraAmt > outstanding {
				extraAmt = outstanding
			}
			outstanding -= extraAmt
			totalPrincipal += extraAmt
			totalCashOut += extraAmt

			events = append(events, ExtraPaymentEvent{
				AtMonth:           installNum,
				Amount:            simRound(extraAmt, 4),
				OutstandingBefore: simRound(outstandingBefore, 4),
				OutstandingAfter:  simRound(math.Max(outstanding, 0), 4),
			})
		}

		rows = append(rows, SimScheduleRow{
			InstallmentNumber: installNum,
			OpeningBalance:    simRound(openBalance, 4),
			PrincipalPayment:  simRound(principalPayment, 4),
			InterestPayment:   simRound(interestPayment, 4),
			ExtraPayment:      simRound(extraAmt, 4),
			ClosingBalance:    simRound(math.Max(outstanding, 0), 4),
			TotalCashOut:      simRound(cashOut+extraAmt, 4),
		})
	}
	return
}

// simReduceInstallment — After each extra payment, re-amortize remaining balance over remaining tenor.
func simReduceInstallment(
	principal, pr float64,
	interestType string,
	tenor int,
	daysInYear float64,
	extraByMonth map[int]float64,
) (rows []SimScheduleRow, events []ExtraPaymentEvent, totalPrincipal, totalInterest, totalCashOut float64) {
	outstanding := principal
	remainingTenor := tenor
	currentPMT := simComputePMT(outstanding, pr, remainingTenor, interestType)

	for installNum := 1; installNum <= tenor && outstanding > 0.0001; installNum++ {
		openBalance := outstanding

		interestPayment := outstanding * pr
		if interestType == string(valueobject.InterestTypeFlat) {
			interestPayment = principal * pr
		}
		principalPayment := currentPMT - interestPayment
		if principalPayment < 0 {
			principalPayment = 0
		}
		if principalPayment > outstanding {
			principalPayment = outstanding
		}

		outstanding -= principalPayment
		remainingTenor--

		totalPrincipal += principalPayment
		totalInterest += interestPayment
		cashOut := principalPayment + interestPayment
		totalCashOut += cashOut

		extraAmt := extraByMonth[installNum]
		if extraAmt > 0 && outstanding > 0.0001 {
			outstandingBefore := outstanding
			if extraAmt > outstanding {
				extraAmt = outstanding
			}
			outstanding -= extraAmt
			totalPrincipal += extraAmt
			totalCashOut += extraAmt

			events = append(events, ExtraPaymentEvent{
				AtMonth:           installNum,
				Amount:            simRound(extraAmt, 4),
				OutstandingBefore: simRound(outstandingBefore, 4),
				OutstandingAfter:  simRound(math.Max(outstanding, 0), 4),
			})

			// Re-amortize: new PMT based on remaining balance and remaining tenor
			if outstanding > 0.0001 && remainingTenor > 0 {
				currentPMT = simComputePMT(outstanding, pr, remainingTenor, interestType)
			}
		}

		rows = append(rows, SimScheduleRow{
			InstallmentNumber: installNum,
			OpeningBalance:    simRound(openBalance, 4),
			PrincipalPayment:  simRound(principalPayment, 4),
			InterestPayment:   simRound(interestPayment, 4),
			ExtraPayment:      simRound(extraAmt, 4),
			ClosingBalance:    simRound(math.Max(outstanding, 0), 4),
			TotalCashOut:      simRound(cashOut+extraAmt, 4),
		})
	}
	return
}

// --- Shared helpers (private, prefixed sim* to avoid collision) ---

// annualToPeriodRate converts an annual rate to a monthly period rate.
func annualToPeriodRate(annualRate float64) float64 {
	return annualRate / 12.0
}

// simComputePMT computes the monthly payment for a given outstanding balance and remaining tenor.
func simComputePMT(outstanding, pr float64, tenor int, interestType string) float64 {
	if interestType == string(valueobject.InterestTypeFlat) {
		daysInYear := 365.0
		totalInterest := outstanding * (pr * 12.0) * (float64(tenor) * 30.0 / daysInYear)
		return (outstanding + totalInterest) / float64(tenor)
	}
	if pr > 0 {
		return (outstanding * pr) / (1 - math.Pow(1+pr, -float64(tenor)))
	}
	return outstanding / float64(tenor)
}

// simRound rounds to the given number of decimal places.
func simRound(v float64, places int) float64 {
	p := math.Pow(10, float64(places))
	return math.Round(v*p) / p
}

func validateSimExtraPaymentRequest(req SimulateExtraPaymentRequest) error {
	if req.Principal <= 0 {
		return ErrSimInvalidPrincipal
	}
	if req.Tenor <= 0 {
		return ErrSimInvalidTenor
	}
	if req.AnnualRate < 0 {
		return ErrSimInvalidRate
	}
	if req.Strategy != StrategyReduceTenor && req.Strategy != StrategyReduceInstallment {
		return fmt.Errorf("%w: got '%s'", ErrSimInvalidStrategy, req.Strategy)
	}
	for _, ep := range req.ExtraPayments {
		if ep.AtMonth < 1 || ep.AtMonth > req.Tenor {
			return fmt.Errorf("%w: got %d (tenor=%d)", ErrSimInvalidAtMonth, ep.AtMonth, req.Tenor)
		}
		if ep.Amount <= 0 {
			return ErrSimInvalidExtraAmount
		}
	}
	return nil
}
