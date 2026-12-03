package usecase

import (
	"context"
	"fmt"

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
