//go:build integration

package integration

import (
	"context"
	"github.com/crediq/core/pkg/util/decimal"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/stretchr/testify/require"
)

func TestDrawdownRepository_RoundTripAndScoping(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	productA := seedCompanyAndProduct(t, db, "co-a")
	seedCompanyAndProduct(t, db, "co-b")

	accounts := repository.NewAccountRepository(db)
	acc := newAccount("co-a", productA)
	require.NoError(t, accounts.Create(ctx, acc))

	repo := repository.NewDrawdownRepository(db)
	d := entity.BuildDrawdown("co-a", acc.ID, "400000.0000")
	require.NoError(t, repo.Create(ctx, d))

	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	txRepo := repository.NewDrawdownRepository(tx)

	got, err := txRepo.GetByIDForUpdate(ctx, "co-a", acc.ID, d.ID)
	require.NoError(t, err)
	require.Equal(t, valueobject.DrawdownStatusAuthorized, got.Status)
	require.Equal(t, "400000.0000", got.Amount)
	require.Nil(t, got.SettledAmount)

	// Another company, or another account, cannot see it.
	_, err = txRepo.GetByIDForUpdate(ctx, "co-b", acc.ID, d.ID)
	require.ErrorIs(t, err, aggregate.ErrDrawdownNotFound)
	_, err = txRepo.GetByIDForUpdate(ctx, "co-a", "other-account", d.ID)
	require.ErrorIs(t, err, aggregate.ErrDrawdownNotFound)
	_, err = txRepo.GetByIDForUpdate(ctx, "co-a", acc.ID, "NEVER-AUTHORIZED")
	require.ErrorIs(t, err, aggregate.ErrDrawdownNotFound)

	// Settle through the aggregate and persist.
	acc.RepaymentStructure = string(valueobject.RepaymentStructureStatement)
	acc.State = valueobject.AccountStateActive
	acc.ReservedAmount = "400000.0000"
	_, err = acc.SettleDrawdown(got, decimal.FromFloat(300000))
	require.NoError(t, err)
	require.NoError(t, txRepo.Update(ctx, got))
	require.NoError(t, tx.Commit())

	tx2, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx2.Rollback()
	again, err := repository.NewDrawdownRepository(tx2).GetByIDForUpdate(ctx, "co-a", acc.ID, d.ID)
	require.NoError(t, err)
	require.Equal(t, valueobject.DrawdownStatusSettled, again.Status)
	require.NotNil(t, again.SettledAmount)
	require.Equal(t, "300000.0000", *again.SettledAmount)
	require.NotNil(t, again.SettledAt)
}
