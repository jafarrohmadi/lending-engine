//go:build integration

package integration

import (
	"context"
	"database/sql"
	"errors"
	"github.com/crediq/core/pkg/util/decimal"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/domain/entity"
	"github.com/crediq/core/internal/pkg/core-engine/domain/service"
	"github.com/crediq/core/internal/pkg/core-engine/domain/valueobject"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/crediq/core/pkg/tenant"
	"github.com/stretchr/testify/require"
)

func asCompany(id string) context.Context {
	return contextdecorator.NewContextDecorator().SetCompanyIDCtx(context.Background(), id)
}

func TestTenantIsolation_RepositoriesNeverCrossCompanies(t *testing.T) {
	db := newTestDB(t)
	bg := context.Background()

	productA := seedCompanyAndProduct(t, db, "co-a")
	productB := seedCompanyAndProduct(t, db, "co-b")

	accounts := repository.NewAccountRepository(db)
	payments := repository.NewPaymentRepository(db)
	txns := repository.NewTransactionRepository(db)
	schedules := repository.NewScheduleRepository(db)
	funding := repository.NewFundingRepository(db)
	products := repository.NewProductRepository(db)

	// Company B owns everything the tests below try to reach from company A.
	accB := newAccount("co-b", productB)
	require.NoError(t, accounts.Create(bg, accB))
	pay := aggregate.BuildPayment("co-b", accB.ID, "100.0000", "IDR", "idem-1", "VA", "BCA", "ref", nil)
	require.NoError(t, payments.Create(bg, pay))
	txn := entity.BuildCreditTransaction("co-b", accB.ID, valueobject.EntryTypeCredit, valueobject.TransactionTypeRepaymentPrincipal, "100.0000", "IDR", "x")
	txn.PaymentID = &pay.ID
	require.NoError(t, txns.Create(bg, txn))
	scheds := service.GenerateSchedules(service.ScheduleParams{
		CompanyID: "co-b", AccountID: accB.ID, Principal: decimal.FromInt(300), InterestRate: decimal.MustParse("0.12"), InterestType: "FLAT",
		Installments: 2, PeriodUnit: "MONTHS", DaysInYear: "365", StartDate: time.Now(),
	})
	require.Len(t, scheds, 2)
	for i := range scheds {
		require.NoError(t, schedules.Create(bg, &scheds[i]))
	}
	src := aggregate.BuildFundingSource("co-b", "F", valueobject.FundingSourceType("EQUITY"), "IDR", "1000.0000")
	require.NoError(t, funding.CreateSource(bg, src))

	// Company A has an account of its own, so "A sees nothing" is not just an empty database.
	accA := newAccount("co-a", productA)
	require.NoError(t, accounts.Create(bg, accA))

	ctxA, ctxB := asCompany("co-a"), asCompany("co-b")

	t.Run("owner can read its own records", func(t *testing.T) {
		got, err := accounts.GetByID(ctxB, accB.ID)
		require.NoError(t, err)
		require.Equal(t, "co-b", got.CompanyID)
		list, err := schedules.ListByAccountID(ctxB, accB.ID)
		require.NoError(t, err)
		require.Len(t, list, 2)
	})

	t.Run("another company gets not-found, never the row", func(t *testing.T) {
		_, err := accounts.GetByID(ctxA, accB.ID)
		require.True(t, errors.Is(err, sql.ErrNoRows), "GetByID: %v", err)

		tx, err := db.BeginTxx(bg, nil)
		require.NoError(t, err)
		defer tx.Rollback()
		_, err = repository.NewAccountRepository(tx).GetByIDForUpdate(ctxA, accB.ID)
		require.True(t, errors.Is(err, sql.ErrNoRows), "GetByIDForUpdate: %v", err)

		_, err = payments.GetByID(ctxA, pay.ID)
		require.True(t, errors.Is(err, sql.ErrNoRows), "payment GetByID: %v", err)

		_, err = products.GetByID(ctxA, productB)
		require.True(t, errors.Is(err, sql.ErrNoRows), "product GetByID: %v", err)

		_, err = funding.GetSourceByID(ctxA, src.ID)
		require.True(t, errors.Is(err, sql.ErrNoRows), "funding source GetByID: %v", err)
	})

	t.Run("lists by account id are empty for another company", func(t *testing.T) {
		p, err := payments.ListByAccountID(ctxA, accB.ID)
		require.NoError(t, err)
		require.Empty(t, p)
		s, err := schedules.ListByAccountID(ctxA, accB.ID)
		require.NoError(t, err)
		require.Empty(t, s)
		tx, err := txns.ListByAccountID(ctxA, accB.ID)
		require.NoError(t, err)
		require.Empty(t, tx)
		tp, err := txns.ListByPaymentID(ctxA, pay.ID)
		require.NoError(t, err)
		require.Empty(t, tp)
		al, err := funding.ListAllocationsByAccountID(ctxA, accB.ID)
		require.NoError(t, err)
		require.Empty(t, al)
	})

	t.Run("active account listing is limited to the caller's company", func(t *testing.T) {
		accA.State = valueobject.AccountStateActive
		accB.State = valueobject.AccountStateActive
		require.NoError(t, accounts.Update(bg, accA))
		require.NoError(t, accounts.Update(bg, accB))

		listA, err := accounts.ListActiveAccounts(ctxA)
		require.NoError(t, err)
		require.Len(t, listA, 1)
		require.Equal(t, accA.ID, listA[0].ID)

		all, err := accounts.ListActiveAccounts(tenant.WithSystemScope(bg))
		require.NoError(t, err)
		require.Len(t, all, 2)
	})

	t.Run("no tenant fails closed", func(t *testing.T) {
		_, err := accounts.GetByID(bg, accB.ID)
		require.ErrorIs(t, err, tenant.ErrScopeRequired)
		_, err = payments.ListByAccountID(bg, accB.ID)
		require.ErrorIs(t, err, tenant.ErrScopeRequired)
		_, err = accounts.ListActiveAccounts(bg)
		require.ErrorIs(t, err, tenant.ErrScopeRequired)
	})
}
