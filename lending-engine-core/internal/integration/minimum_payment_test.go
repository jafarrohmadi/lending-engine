//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crediq/core/internal/pkg/core-engine/repository"
)

// F-42: the account stores the product's minimum payment percentage (migration 000012); accounts
// that existed before keep the 10% they were billed with.
func TestAccount_StoresMinimumPaymentPercentage(t *testing.T) {
	db := newTestDB(t)
	product := seedCompanyAndProduct(t, db, "co-a")
	ctx := asCompany("co-a")
	repo := repository.NewAccountRepository(db)

	acc := newAccount("co-a", product)
	acc.MinimumPaymentPercentage = "0.2500"
	require.NoError(t, repo.Create(ctx, acc))
	got, err := repo.GetByID(ctx, acc.ID)
	require.NoError(t, err)
	require.Equal(t, "0.2500", got.MinimumPaymentPercentage)

	// A row written without the column (as before the migration) gets the old 10%.
	_, err = db.Exec(`UPDATE credit_accounts SET minimum_payment_percentage = DEFAULT WHERE id = $1`, acc.ID)
	require.NoError(t, err)
	got, err = repo.GetByID(ctx, acc.ID)
	require.NoError(t, err)
	require.Equal(t, "0.1000", got.MinimumPaymentPercentage)
}

// Overpayment journal: the advance-payment GL code is stored on the product and the account
// (migration 000013).
func TestGLAdvancePaymentCode_IsStored(t *testing.T) {
	db := newTestDB(t)
	productID := seedCompanyAndProduct(t, db, "co-a")
	ctx := asCompany("co-a")
	_, err := db.Exec(`UPDATE credit_products SET gl_advance_payment_code = '2100' WHERE id = $1`, productID)
	require.NoError(t, err)
	product, err := repository.NewProductRepository(db).GetByID(ctx, productID)
	require.NoError(t, err)
	require.Equal(t, "2100", product.GLAdvancePaymentCode)

	repo := repository.NewAccountRepository(db)
	acc := newAccount("co-a", productID)
	acc.GLAdvancePaymentCode = product.GLAdvancePaymentCode
	require.NoError(t, repo.Create(ctx, acc))
	got, err := repo.GetByID(ctx, acc.ID)
	require.NoError(t, err)
	require.Equal(t, "2100", got.GLAdvancePaymentCode)
}
