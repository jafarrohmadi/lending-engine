//go:build integration

package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crediq/core/api/middleware"
	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/crediq/core/internal/pkg/idempotency"
	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/stretchr/testify/require"
)

// F-04: twenty identical payment requests, fired together at the real store, record one payment.
func TestIdempotency_TwentyConcurrentPaymentsRecordOne(t *testing.T) {
	db := newTestDB(t)
	store := idempotency.NewPostgresStore(db)
	cd := contextdecorator.NewContextDecorator()
	payments := repository.NewPaymentRepository(db)
	seedCompanyAndProduct(t, db, "co-a")
	acc := newAccount("co-a", "prod-co-a")
	require.NoError(t, repository.NewAccountRepository(db).Create(context.Background(), acc))

	var handlerRuns int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&handlerRuns, 1)
		time.Sleep(50 * time.Millisecond) // widen the race window
		p := aggregate.BuildPayment("co-a", acc.ID, "100.0000", "IDR", cd.GetIdempotencyKeyCtx(r.Context()), "VA", "BCA", "ref", nil)
		if err := payments.Create(r.Context(), p); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"payment_id":"` + p.ID + `"}`))
	})
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(cd.SetCompanyIDCtx(r.Context(), "co-a"))
		middleware.IdempotencyWithStore(cd, store)(handler).ServeHTTP(w, r)
	})

	const n = 20
	codes := make([]int, n)
	bodies := make([]string, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/"+acc.ID+"/payments", strings.NewReader(`{"amount":"100"}`))
			req.Header.Set("X-Idempotency-Key", "pay-abc")
			w := httptest.NewRecorder()
			wrapped.ServeHTTP(w, req)
			codes[i], bodies[i] = w.Code, w.Body.String()
		}(i)
	}
	close(start)
	wg.Wait()

	require.Equal(t, int32(1), atomic.LoadInt32(&handlerRuns), "handler must run exactly once")
	var recorded int
	require.NoError(t, db.Get(&recorded, `SELECT COUNT(*) FROM payments WHERE idempotency_key = 'pay-abc'`))
	require.Equal(t, 1, recorded, "exactly one payment row")
	for i, c := range codes {
		require.Contains(t, []int{http.StatusOK, http.StatusConflict}, c, "request %d got %d", i, c)
	}

	// After it finished, a retry gets the original answer.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/"+acc.ID+"/payments", strings.NewReader(`{"amount":"100"}`))
	req.Header.Set("X-Idempotency-Key", "pay-abc")
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "true", w.Header().Get("Idempotent-Replayed"))
	require.Contains(t, w.Body.String(), "payment_id")
	require.Equal(t, int32(1), atomic.LoadInt32(&handlerRuns))
}

func TestIdempotencyStore_Lifecycle(t *testing.T) {
	db := newTestDB(t)
	store := idempotency.NewPostgresStore(db)
	ctx := context.Background()

	out, _, err := store.Claim(ctx, "co-a", "k", "hash1", "POST", "/p")
	require.NoError(t, err)
	require.Equal(t, middleware.ClaimAcquired, out)

	out, _, _ = store.Claim(ctx, "co-a", "k", "hash1", "POST", "/p")
	require.Equal(t, middleware.ClaimInProgress, out)

	out, _, _ = store.Claim(ctx, "co-a", "k", "OTHER", "POST", "/p")
	require.Equal(t, middleware.ClaimMismatch, out)

	// Another company may reuse the same key text.
	out, _, _ = store.Claim(ctx, "co-b", "k", "hash1", "POST", "/p")
	require.Equal(t, middleware.ClaimAcquired, out)

	require.NoError(t, store.Complete(ctx, "co-a", "k", 201, []byte(`{"ok":true}`), "application/json"))
	out, rec, _ := store.Claim(ctx, "co-a", "k", "hash1", "POST", "/p")
	require.Equal(t, middleware.ClaimReplay, out)
	require.Equal(t, 201, rec.ResponseStatus)
	require.Equal(t, `{"ok":true}`, string(rec.ResponseBody))
	require.Equal(t, "application/json", rec.ContentType)

	// Release only frees a claim that is still in progress.
	require.NoError(t, store.Release(ctx, "co-a", "k"))
	out, _, _ = store.Claim(ctx, "co-a", "k", "hash1", "POST", "/p")
	require.Equal(t, middleware.ClaimReplay, out)

	require.NoError(t, store.Release(ctx, "co-b", "k"))
	out, _, _ = store.Claim(ctx, "co-b", "k", "hash1", "POST", "/p")
	require.Equal(t, middleware.ClaimAcquired, out)
}

func TestIdempotencyStore_AbandonedClaimCanBeTakenOver(t *testing.T) {
	db := newTestDB(t)
	store := idempotency.NewPostgresStore(db)
	ctx := context.Background()

	out, _, _ := store.Claim(ctx, "co-a", "k", "h", "POST", "/p")
	require.Equal(t, middleware.ClaimAcquired, out)
	_, err := db.Exec(`UPDATE idempotency_keys SET created_at = now() - interval '10 minutes'`)
	require.NoError(t, err)

	out, _, _ = store.Claim(ctx, "co-a", "k", "h", "POST", "/p")
	require.Equal(t, middleware.ClaimAcquired, out, "a claim older than the stale limit is taken over")
	out, _, _ = store.Claim(ctx, "co-a", "k", "h", "POST", "/p")
	require.Equal(t, middleware.ClaimInProgress, out, "and is fresh again after the takeover")
}

func TestIdempotencyStore_DeleteOlderThan(t *testing.T) {
	db := newTestDB(t)
	store := idempotency.NewPostgresStore(db)
	ctx := context.Background()
	_, _, _ = store.Claim(ctx, "co-a", "old", "h", "POST", "/p")
	_, _, _ = store.Claim(ctx, "co-a", "new", "h", "POST", "/p")
	_, err := db.Exec(`UPDATE idempotency_keys SET created_at = now() - interval '2 days' WHERE idem_key = 'old'`)
	require.NoError(t, err)

	n, err := store.DeleteOlderThan(ctx, 24*time.Hour)
	require.NoError(t, err)
	require.Equal(t, int64(1), n)
}

// Second guard: the database refuses a second payment with the same key for a company.
func TestPayments_UniqueIdempotencyKeyPerCompany(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	seedCompanyAndProduct(t, db, "co-a")
	seedCompanyAndProduct(t, db, "co-b")
	accA := newAccount("co-a", "prod-co-a")
	accB := newAccount("co-b", "prod-co-b")
	accounts := repository.NewAccountRepository(db)
	require.NoError(t, accounts.Create(ctx, accA))
	require.NoError(t, accounts.Create(ctx, accB))
	payments := repository.NewPaymentRepository(db)

	first := aggregate.BuildPayment("co-a", accA.ID, "1.0000", "IDR", "same", "VA", "BCA", "r", nil)
	require.NoError(t, payments.Create(ctx, first))

	dup := aggregate.BuildPayment("co-a", accA.ID, "1.0000", "IDR", "same", "VA", "BCA", "r", nil)
	require.Error(t, payments.Create(ctx, dup), "same company, same key must be refused")

	otherCompany := aggregate.BuildPayment("co-b", accB.ID, "1.0000", "IDR", "same", "VA", "BCA", "r", nil)
	require.NoError(t, payments.Create(ctx, otherCompany), "another company may use the same key text")

	noKey1 := aggregate.BuildPayment("co-a", accA.ID, "1.0000", "IDR", "", "VA", "BCA", "r", nil)
	noKey2 := aggregate.BuildPayment("co-a", accA.ID, "1.0000", "IDR", "", "VA", "BCA", "r", nil)
	require.NoError(t, payments.Create(ctx, noKey1))
	require.NoError(t, payments.Create(ctx, noKey2), "empty keys are not constrained")
}
