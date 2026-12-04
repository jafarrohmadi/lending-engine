package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	"github.com/crediq/core/internal/delivery/rest/response"
	"github.com/crediq/core/pkg/contextdecorator"
)

// maxIdempotentBodyBytes bounds how much of a request body is buffered to fingerprint it.
const maxIdempotentBodyBytes = 1 << 20

// IdempotencyOutcome is what the store decided when a request tried to claim its key.
type IdempotencyOutcome int

const (
	// ClaimAcquired: the key was new (or abandoned); this request must run the handler.
	ClaimAcquired IdempotencyOutcome = iota + 1
	// ClaimReplay: the same request already finished; return the stored response.
	ClaimReplay
	// ClaimMismatch: the key was used before for a different method, path or body.
	ClaimMismatch
	// ClaimInProgress: the same request is still running.
	ClaimInProgress
)

// IdempotencyRecord is a stored response.
type IdempotencyRecord struct {
	ResponseStatus int
	ResponseBody   []byte
	ContentType    string
}

// IdempotencyStore remembers which requests were already handled. Claim must be atomic: when
// many requests claim the same key at once, exactly one gets ClaimAcquired.
type IdempotencyStore interface {
	Claim(ctx context.Context, companyID, key, requestHash, method, path string) (IdempotencyOutcome, *IdempotencyRecord, error)
	// Complete stores the response of the request that holds the claim.
	Complete(ctx context.Context, companyID, key string, status int, body []byte, contentType string) error
	// Release drops the claim so the client can retry with the same key.
	Release(ctx context.Context, companyID, key string) error
}

// IdempotencyWithStore makes mutating requests safe to retry.
//
// POST, PATCH, PUT and DELETE need an X-Idempotency-Key. The first request with a key runs;
// a repeat of the same request returns the stored response (header Idempotent-Replayed: true)
// without running again; the same key with a different method, path or body is 422; a repeat
// while the first is still running is 409. Responses with status 500 or above are not stored,
// so the client can retry. If the store cannot be reached the request is refused (503): running
// it without protection could post money twice.
func IdempotencyWithStore(contextDecorator *contextdecorator.ContextDecorator, store IdempotencyStore) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost && r.Method != http.MethodPatch && r.Method != http.MethodPut && r.Method != http.MethodDelete {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get(contextdecorator.IdempotencyKeyHeaderKey)
			if key == "" || len(key) > 255 {
				response.JSON(w, http.StatusBadRequest, response.BuildErrorResponse(response.ValidationError))
				return
			}

			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxIdempotentBodyBytes))
			if err != nil {
				response.JSON(w, http.StatusRequestEntityTooLarge, response.BuildErrorResponse(response.ValidationError))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))

			companyID := contextDecorator.GetCompanyIDCtx(r.Context())
			hash := fingerprint(r.Method, r.URL.RequestURI(), body)

			outcome, stored, err := store.Claim(r.Context(), companyID, key, hash, r.Method, r.URL.Path)
			if err != nil {
				writeIdempotencyError(w, http.StatusServiceUnavailable, "IDEMPOTENCY_UNAVAILABLE", "Cannot verify idempotency right now. Retry shortly.")
				return
			}

			switch outcome {
			case ClaimReplay:
				if stored.ContentType != "" {
					w.Header().Set("Content-Type", stored.ContentType)
				}
				w.Header().Set("Idempotent-Replayed", "true")
				w.WriteHeader(stored.ResponseStatus)
				_, _ = w.Write(stored.ResponseBody)
				return
			case ClaimMismatch:
				writeIdempotencyError(w, http.StatusUnprocessableEntity, "IDEMPOTENCY_KEY_REUSED", "This idempotency key was already used for a different request.")
				return
			case ClaimInProgress:
				writeIdempotencyError(w, http.StatusConflict, "IDEMPOTENCY_IN_PROGRESS", "A request with this idempotency key is still being processed.")
				return
			}

			ctx := contextDecorator.SetIdempotencyKeyCtx(r.Context(), key)
			rec := &responseRecorder{header: http.Header{}, status: http.StatusOK}

			finished := false
			defer func() {
				if !finished {
					// The handler panicked. Free the key so the client can retry.
					_ = store.Release(context.WithoutCancel(ctx), companyID, key)
				}
			}()
			next.ServeHTTP(rec, r.WithContext(ctx))
			finished = true

			if rec.status >= http.StatusInternalServerError {
				_ = store.Release(context.WithoutCancel(ctx), companyID, key)
			} else if err := store.Complete(context.WithoutCancel(ctx), companyID, key, rec.status, rec.body.Bytes(), rec.header.Get("Content-Type")); err != nil {
				// The work is done but the answer could not be saved. Keep the claim: a retry
				// gets 409 (in progress) until it expires, which is safer than running twice.
				_ = err
			}

			for name, values := range rec.header {
				for _, v := range values {
					w.Header().Add(name, v)
				}
			}
			w.WriteHeader(rec.status)
			_, _ = w.Write(rec.body.Bytes())
		})
	}
}

func fingerprint(method, path string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(method))
	h.Write([]byte{'\n'})
	h.Write([]byte(path))
	h.Write([]byte{'\n'})
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

func writeIdempotencyError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status_code": status,
		"error_code":  code,
		"message":     msg,
	})
}

// responseRecorder buffers a handler's response so it can be stored before it is sent.
type responseRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *responseRecorder) Header() http.Header         { return r.header }
func (r *responseRecorder) WriteHeader(status int)      { r.status = status }
func (r *responseRecorder) Write(b []byte) (int, error) { return r.body.Write(b) }
