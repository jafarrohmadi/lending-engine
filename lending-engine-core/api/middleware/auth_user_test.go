package middleware

import (
	"net/http"
	"testing"

	"github.com/crediq/core/pkg/contextdecorator"
	"github.com/stretchr/testify/assert"
)

// F-23: the ledger records the signed-in user, so RequireAuth must put the token's user id where
// the transaction repository reads it.
func TestRequireAuth_PutsTheUserIDInTheContext(t *testing.T) {
	t.Setenv("AUTH_REQUIRED", "true")
	var got string
	h := RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = contextdecorator.NewContextDecorator().GetUserIDCtx(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	assert.Equal(t, http.StatusOK, serve(h, "GET", "/api/v1/products", tokenFor(t, "OPS")))
	assert.Equal(t, "u-OPS", got)
}
