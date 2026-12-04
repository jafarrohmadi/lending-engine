package usecase

import (
	"context"
	"fmt"
	"github.com/crediq/core/pkg/validation"

	"github.com/crediq/core/internal/pkg/module/application/command"
	"github.com/crediq/core/internal/pkg/module/domain/aggregate"
	"github.com/crediq/core/internal/pkg/module/domain/valueobject"
	"github.com/crediq/core/internal/pkg/module/repository"
)

type CreateProductUsecase interface {
	Execute(ctx context.Context, cmd command.CreateProductCommand) (*aggregate.CreditProduct, error)
}

type createProductUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewCreateProductUsecase(tm repository.TransactionManager) CreateProductUsecase {
	return &createProductUsecaseImpl{
		txManager: tm,
	}
}

func (u *createProductUsecaseImpl) Execute(ctx context.Context, cmd command.CreateProductCommand) (*aggregate.CreditProduct, error) {
	product := aggregate.BuildCreditProduct(
		cmd.CompanyID,
		cmd.Name,
		valueobject.RepaymentStructure(cmd.RepaymentStructure),
		cmd.CurrencyCode,
		cmd.MinLoanAmount,
		cmd.MaxLoanAmount,
		cmd.InterestRate,
		valueobject.InterestType(cmd.InterestType),
	)

	// Map the rest of the 30+ configuration fields
	if err := validateProductRates(cmd.InterestRate, cmd.PenaltyRate, cmd.EnableInterestPenaltyCap, cmd.InterestPenaltyCapPercentage); err != nil {
		return nil, err
	}
	if err := validateRepaymentPeriodUnit(cmd.RepaymentStructure, cmd.RepaymentPeriodUnit); err != nil {
		return nil, err
	}
	if err := validateMinimumPayment(cmd.MinimumPaymentPercentage); err != nil {
		return nil, err
	}

	defaultNum := func(v string) string {
		if v == "" {
			return "0"
		}
		return v
	}

	product.MinTenor = cmd.MinTenor
	product.MaxTenor = cmd.MaxTenor
	product.MaxRestructureCount = cmd.MaxRestructureCount
	product.RepaymentNumberOfInstallments = cmd.RepaymentNumberOfInstallments
	product.RepaymentPeriodUnit = valueobject.RepaymentPeriodUnit(cmd.RepaymentPeriodUnit)
	product.PenaltyRate = defaultNum(cmd.PenaltyRate)
	product.RepaymentAllocationOrder = cmd.RepaymentAllocationOrder
	product.ProcessingFeeValue = defaultNum(cmd.ProcessingFeeValue)
	product.ProcessingFeeType = valueobject.FeeType(cmd.ProcessingFeeType)
	product.ProcessingFeeFrequency = valueobject.FeeFrequency(cmd.ProcessingFeeFrequency)
	product.MinimumPaymentPercentage = defaultNum(cmd.MinimumPaymentPercentage)
	product.OverpaymentHandling = valueobject.OverpaymentHandling(cmd.OverpaymentHandling)
	product.ReamortizationStrategy = valueobject.ReamortizationStrategy(cmd.ReamortizationStrategy)
	product.RestructureFeeHandling = valueobject.RestructureFeeHandling(cmd.RestructureFeeHandling)
	product.ArrearsTolerancePeriod = cmd.ArrearsTolerancePeriod
	product.DefaultDPDThreshold = cmd.DefaultDPDThreshold
	product.StatementDueDays = cmd.StatementDueDays
	product.EnableInterestPenaltyCap = cmd.EnableInterestPenaltyCap
	product.InterestPenaltyCapPercentage = defaultNum(cmd.InterestPenaltyCapPercentage)
	product.PenaltyBookingType = valueobject.PenaltyBookingType(cmd.PenaltyBookingType)
	product.EnableJournalEntries = cmd.EnableJournalEntries
	product.GLCashAccountCode = cmd.GLCashAccountCode
	product.GLPrincipalPortfolioCode = cmd.GLPrincipalPortfolioCode
	product.GLInterestReceivableCode = cmd.GLInterestReceivableCode
	product.GLInterestIncomeCode = cmd.GLInterestIncomeCode
	product.GLPenaltyIncomeCode = cmd.GLPenaltyIncomeCode
	product.GLFeeIncomeCode = cmd.GLFeeIncomeCode
	product.GLBadDebtExpenseCode = cmd.GLBadDebtExpenseCode
	product.GLAdvancePaymentCode = cmd.GLAdvancePaymentCode

	// Set DaysInYear string directly, default to 365 if empty
	if cmd.DaysInYear != "" {
		product.DaysInYear = cmd.DaysInYear
	} else {
		product.DaysInYear = "365"
	}

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		return uow.ProductRepo().Create(ctx, product)
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

// validateProductRates rejects rates that were almost certainly typed as percentages. The engine
// reads them as fractions: interest_rate 0.12 is 12% a year, penalty_rate 0.001 is 0.1% a day,
// and a cap of 1.0 is 100% of the principal. The demo app once sent a cap of "100", which the
// engine read as 10,000% and so never capped anything.
func validateProductRates(interestRate, penaltyRate string, capEnabled bool, capPercentage string) error {
	if err := validation.Fraction("interest_rate", interestRate, 5, true); err != nil {
		return err
	}
	if err := validation.Fraction("penalty_rate", penaltyRate, 1, true); err != nil {
		return err
	}
	if capEnabled {
		if capPercentage == "" {
			return fmt.Errorf("%w: interest_penalty_cap_percentage is required when the cap is enabled (1.0 means 100%%)", validation.ErrInvalid)
		}
		if err := validation.Fraction("interest_penalty_cap_percentage", capPercentage, 10, false); err != nil {
			return err
		}
	}
	return nil
}

// validateMinimumPayment checks minimum_payment_percentage, the fraction of a statement's balance
// due as minimum payment (0.10 is 10%; unset or 0 means the 10% default). Statement accounts
// snapshot it at origination (F-42).
func validateMinimumPayment(value string) error {
	return validation.Fraction("minimum_payment_percentage", value, 1, true)
}

// validateRepaymentPeriodUnit accepts only the units the schedule generator can move due dates by
// (DAYS, WEEKS, MONTHS). With an empty unit or YEARS the generator falls back to monthly due dates
// while flat interest is computed for N days or N years (F-28). Statement-based products have no
// installment schedule, so they may omit the unit.
func validateRepaymentPeriodUnit(structure, unit string) error {
	switch valueobject.RepaymentPeriodUnit(unit) {
	case valueobject.PeriodDays, valueobject.PeriodWeeks, valueobject.PeriodMonths:
		return nil
	case "":
		if valueobject.RepaymentStructure(structure) == valueobject.RepaymentStructureStatement {
			return nil
		}
		return fmt.Errorf("%w: repayment_period_unit is required (DAYS, WEEKS or MONTHS)", validation.ErrInvalid)
	default:
		return fmt.Errorf("%w: repayment_period_unit %q is not supported (use DAYS, WEEKS or MONTHS)", validation.ErrInvalid, unit)
	}
}
