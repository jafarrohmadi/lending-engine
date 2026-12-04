package usecase

import (
	"context"
	"fmt"

	"github.com/crediq/core/internal/pkg/core-engine/application/command"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

type OriginateAccountUsecase interface {
	Execute(ctx context.Context, cmd command.OriginateAccountCommand) (*aggregate.CreditAccount, error)
}

type originateAccountUsecaseImpl struct {
	txManager repository.TransactionManager
}

func NewOriginateAccountUsecase(txManager repository.TransactionManager) OriginateAccountUsecase {
	return &originateAccountUsecaseImpl{
		txManager: txManager,
	}
}

func (u *originateAccountUsecaseImpl) Execute(ctx context.Context, cmd command.OriginateAccountCommand) (*aggregate.CreditAccount, error) {
	var account *aggregate.CreditAccount

	err := u.txManager.ExecuteInTx(ctx, func(uow repository.UnitOfWork) error {
		product, err := uow.ProductRepo().GetByID(ctx, cmd.ProductVersionID)
		if err != nil {
			return fmt.Errorf("failed to fetch credit product template %s: %w", cmd.ProductVersionID, err)
		}

		if product.IsSimulation {
			return aggregate.ErrSimulationProductOrigination
		}

		billingCycleDate := cmd.BillingCycleDate
		if billingCycleDate <= 0 {
			billingCycleDate = 1
		}

		account = aggregate.BuildCreditAccount(aggregate.BuildCreditAccountParams{
			CompanyID:                     cmd.CompanyID,
			ProductVersionID:              cmd.ProductVersionID,
			UserID:                        cmd.UserID,
			CurrencyCode:                  cmd.CurrencyCode,
			CreditLimit:                   cmd.CreditLimit,
			RepaymentStructure:            product.RepaymentStructure,
			RepaymentNumberOfInstallments: product.RepaymentNumberOfInstallments,
			RepaymentPeriodUnit:           product.RepaymentPeriodUnit,
			InterestRate:                  product.InterestRate,
			InterestType:                  product.InterestType,
			DaysInYear:                    product.DaysInYear,
			PenaltyRate:                   product.PenaltyRate,
			RepaymentAllocationOrder:      product.RepaymentAllocationOrder,
			OverpaymentHandling:           product.OverpaymentHandling,
			BillingCycleDate:              billingCycleDate,
			MaxRestructureCount:           product.MaxRestructureCount,
			ReamortizationStrategy:        product.ReamortizationStrategy,
			RestructureFeeHandling:        product.RestructureFeeHandling,
			EnableInterestPenaltyCap:      product.EnableInterestPenaltyCap,
			InterestPenaltyCapPercentage:  product.InterestPenaltyCapPercentage,
			MinimumPaymentPercentage:      product.MinimumPaymentPercentage,
			ArrearsTolerancePeriod:        product.ArrearsTolerancePeriod,
			DefaultDPDThreshold:           product.DefaultDPDThreshold,
			StatementDueDays:              product.StatementDueDays,
			EnableJournalEntries:          product.EnableJournalEntries,
			AccountDirection:              product.AccountDirection,
			PenaltyBookingType:            product.PenaltyBookingType,
			GLCashAccountCode:             product.GLCashAccountCode,
			GLPrincipalPortfolioCode:      product.GLPrincipalPortfolioCode,
			GLInterestReceivableCode:      product.GLInterestReceivableCode,
			GLInterestIncomeCode:          product.GLInterestIncomeCode,
			GLPenaltyIncomeCode:           product.GLPenaltyIncomeCode,
			GLFeeIncomeCode:               product.GLFeeIncomeCode,
			GLBadDebtExpenseCode:          product.GLBadDebtExpenseCode,
			GLAdvancePaymentCode:          product.GLAdvancePaymentCode,
			Metadata:                      cmd.Metadata,
		})

		if err := uow.AccountRepo().Create(ctx, account); err != nil {
			return fmt.Errorf("failed to create account: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return account, nil
}
