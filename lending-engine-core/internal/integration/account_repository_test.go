//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/stretchr/testify/require"
)

func newAccount(companyID, productID string) *aggregate.CreditAccount {
	return aggregate.BuildCreditAccount(aggregate.BuildCreditAccountParams{
		CompanyID: companyID, ProductVersionID: productID, UserID: "u1", CurrencyCode: "IDR",
		CreditLimit: "3000000.0000", RepaymentStructure: "INSTALLMENT_BASED",
		RepaymentNumberOfInstallments: 3, RepaymentPeriodUnit: "MONTHS", InterestRate: "0.1200",
		InterestType: "DECLINING_BALANCE", DaysInYear: "365", PenaltyRate: "0.0010",
		RepaymentAllocationOrder: "PENALTY,FEE,INTEREST,PRINCIPAL", OverpaymentHandling: "ADVANCE_PAYMENT",
		DefaultDPDThreshold: 90, StatementDueDays: 15, ReamortizationStrategy: "PROPORTIONAL",
		RestructureFeeHandling: "SEPARATE_BILLING", MaxRestructureCount: 2, InterestPenaltyCapPercentage: "0.0000",
	})
}

// F-06: Update used to leave out original_principal and the restructured terms, so they were
// silently lost after every save.
func TestAccountRepository_UpdatePersistsAllMutableFields(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	productID := seedCompanyAndProduct(t, db, "co-a")
	repo := repository.NewAccountRepository(db)

	acc := newAccount("co-a", productID)
	require.NoError(t, repo.Create(ctx, acc))

	acc.OriginalPrincipal = "3000000.0000"
	acc.InterestRate = "0.0900"
	acc.RepaymentNumberOfInstallments = 6
	acc.ReamortizationStrategy = "LAST_INSTALLMENT"
	acc.RestructureFeeHandling = "CAPITALIZE"
	require.NoError(t, repo.Update(ctx, acc))

	got, err := repo.GetByID(asCompany("co-a"), acc.ID)
	require.NoError(t, err)
	require.Equal(t, "3000000.0000", got.OriginalPrincipal)
	require.Equal(t, "0.0900", got.InterestRate)
	require.Equal(t, 6, got.RepaymentNumberOfInstallments)
	require.Equal(t, "LAST_INSTALLMENT", got.ReamortizationStrategy)
	require.Equal(t, "CAPITALIZE", got.RestructureFeeHandling)
}
