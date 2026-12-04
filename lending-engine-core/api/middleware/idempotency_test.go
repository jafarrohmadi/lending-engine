package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memoryStore is a small in-memory IdempotencyStore with the same rules as the Postgres one.
type memoryStore struct {
	mu   sync.Mutex
	rows map[string]*memoryRow
}

type memoryRow struct {
	hash        string
	completed   bool
	status      int
	body        []byte
	contentType string
}

func newMemoryStore() *memoryStore { return &memoryStore{rows: map[string]*memoryRow{}} }

func (s *memoryStore) Claim(_ context.Context, companyID, key, hash, _, _ string) (IdempotencyOutcome, *IdempotencyRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := companyID + "|" + key
	row, ok := s.rows[id]
	if !ok {
		s.rows[id] = &memoryRow{hash: hash}
		return ClaimAcquired, nil, nil
	}
	if row.hash != hash {
		return ClaimMismatch, nil, nil
	}
	if !row.completed {
		return ClaimInProgress, nil, nil
	}
	return ClaimReplay, &IdempotencyRecord{ResponseStatus: row.status, ResponseBody: row.body, ContentType: row.contentType}, nil
}

func (s *memoryStore) Complete(_ context.Context, companyID, key string, status int, body []byte, contentType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.rows[companyID+"|"+key]
	row.completed, row.status, row.body, row.contentType = true, status, body, contentType
	return nil
}

func (s *memoryStore) Release(_ context.Context, companyID, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rows, companyID+"|"+key)
	return nil
}

func idempotencyHandler(store IdempotencyStore, next http.Handler) http.Handler {
	cd := contextdecorator.NewContextDecorator()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(cd.SetCompanyIDCtx(r.Context(), "co-1"))
		IdempotencyWithStore(cd, store)(next).ServeHTTP(w, r)
	})
}

func post(h http.Handler, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/a/payments", strings.NewReader(body))
	if key != "" {
		req.Header.Set("X-Idempotency-Key", key)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func countingHandler(calls *int32, status int, body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	})
}

func TestIdempotency_MissingKeyIsBadRequest(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, 200, `{}`))
	assert.Equal(t, http.StatusBadRequest, post(h, "", `{"amount":"1"}`).Code)
	assert.Equal(t, int32(0), calls)
}

func TestIdempotency_ReadRequestsAreNotTouched(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, 200, `{}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/credit-accounts", nil))
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, int32(1), calls)
}

// F-04: the same key and body must run the handler once and replay the first answer.
func TestIdempotency_ReplaysTheStoredResponse(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, http.StatusCreated, `{"id":"pay-1"}`))

	first := post(h, "k1", `{"amount":"1"}`)
	second := post(h, "k1", `{"amount":"1"}`)

	assert.Equal(t, int32(1), calls, "the handler must run once")
	assert.Equal(t, http.StatusCreated, first.Code)
	assert.Equal(t, http.StatusCreated, second.Code)
	assert.Equal(t, `{"id":"pay-1"}`, second.Body.String())
	assert.Equal(t, "application/json", second.Header().Get("Content-Type"))
	assert.Equal(t, "true", second.Header().Get("Idempotent-Replayed"))
	assert.Empty(t, first.Header().Get("Idempotent-Replayed"))
}

func TestIdempotency_SameKeyDifferentBodyIs422(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, 200, `{}`))
	post(h, "k1", `{"amount":"1"}`)

	w := post(h, "k1", `{"amount":"999"}`)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, int32(1), calls)
}

func TestIdempotency_SameKeyDifferentPathIs422(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, 200, `{}`))
	post(h, "k1", `{"amount":"1"}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/credit-accounts/OTHER/payments", strings.NewReader(`{"amount":"1"}`))
	req.Header.Set("X-Idempotency-Key", "k1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, int32(1), calls)
}

// A server error must not be remembered: the client has to be able to retry with the same key.
func TestIdempotency_ServerErrorReleasesTheKey(t *testing.T) {
	var calls int32
	status := int32(http.StatusInternalServerError)
	h := idempotencyHandler(newMemoryStore(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(int(atomic.LoadInt32(&status)))
	}))

	assert.Equal(t, http.StatusInternalServerError, post(h, "k1", `{}`).Code)
	atomic.StoreInt32(&status, http.StatusOK)
	assert.Equal(t, http.StatusOK, post(h, "k1", `{}`).Code)
	assert.Equal(t, int32(2), calls)
}

func TestIdempotency_ClientErrorIsReplayed(t *testing.T) {
	var calls int32
	h := idempotencyHandler(newMemoryStore(), countingHandler(&calls, http.StatusUnprocessableEntity, `{"error":"x"}`))
	post(h, "k1", `{}`)
	w := post(h, "k1", `{}`)
	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, int32(1), calls)
}

func TestIdempotency_PanicReleasesTheKey(t *testing.T) {
	store := newMemoryStore()
	panicking := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	h := idempotencyHandler(store, panicking)

	require.Panics(t, func() { post(h, "k1", `{}`) })

	var calls int32
	h2 := idempotencyHandler(store, countingHandler(&calls, 200, `{}`))
	assert.Equal(t, http.StatusOK, post(h2, "k1", `{}`).Code)
	assert.Equal(t, int32(1), calls)
}

// F-04 (race): twenty identical requests at once run the handler exactly once.
func TestIdempotency_ConcurrentIdenticalRequestsRunOnce(t *testing.T) {
	var calls int32
	release := make(chan struct{})
	h := idempotencyHandler(newMemoryStore(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		<-release // hold the first request open so the others arrive while it is in progress
		w.WriteHeader(http.StatusCreated)
	}))

	const n = 20
	codes := make(chan int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- post(h, "same-key", `{"amount":"1"}`).Code
		}()
	}
	// Let the 19 losers get their 409, then finish the winner.
	for atomic.LoadInt32(&calls) == 0 {
	}
	close(release)
	wg.Wait()
	close(codes)

	counts := map[int]int{}
	for c := range codes {
		counts[c]++
	}
	assert.Equal(t, int32(1), calls, "exactly one request may reach the handler")
	assert.GreaterOrEqual(t, counts[http.StatusCreated], 1, "the winner succeeds")
	assert.Equal(t, n, counts[http.StatusCreated]+counts[http.StatusConflict], "everyone else gets 409 in progress, or the replayed 201 if they arrive after completion")
}

type failingStore struct{ memoryStore }

func (f *failingStore) Claim(context.Context, string, string, string, string, string) (IdempotencyOutcome, *IdempotencyRecord, error) {
	return 0, nil, assert.AnError
}

// If the store is down the request is refused rather than run without protection.
func TestIdempotency_StoreFailureFailsClosed(t *testing.T) {
	var calls int32
	h := idempotencyHandler(&failingStore{*newMemoryStore()}, countingHandler(&calls, 200, `{}`))
	w := post(h, "k1", `{}`)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Equal(t, int32(0), calls)
}
