//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/stretchr/testify/require"
)

// F-23 (owner decision 2026-12-04): every ledger transaction records who caused it. The user comes
// from the request context; background jobs (EOD) have no user and store NULL.
func TestTransactions_RecordTheirAuthor(t *testing.T) {
	db := newTestDB(t)
	bg := context.Background()
	product := seedCompanyAndProduct(t, db, "co-a")
	acc := newAccount("co-a", product)
	require.NoError(t, repository.NewAccountRepository(db).Create(bg, acc))
	txns := repository.NewTransactionRepository(db)

	asUser := contextdecorator.NewContextDecorator().SetUserIDCtx(asCompany("co-a"), "usr-ops-01")
	byUser := entity.BuildCreditTransaction("co-a", acc.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPrincipal, "10.0000", "IDR", "x")
	require.NoError(t, txns.Create(asUser, byUser))

	bySystem := entity.BuildCreditTransaction("co-a", acc.ID, valueobject.EntryTypeDebit, valueobject.TransactionTypeInterestAccrual, "1.0000", "IDR", "EOD")
	require.NoError(t, txns.Create(asCompany("co-a"), bySystem))

	stored, err := txns.ListByAccountID(asCompany("co-a"), acc.ID)
	require.NoError(t, err)
	require.Len(t, stored, 2)
	authors := map[string]*string{}
	for _, s := range stored {
		authors[s.ID] = s.CreatedBy
	}
	require.NotNil(t, authors[byUser.ID])
	require.Equal(t, "usr-ops-01", *authors[byUser.ID])
	require.Nil(t, authors[bySystem.ID])
}
