package exception

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/domain/aggregate"
)

func TestHandleError_CurrencyMismatchIs422(t *testing.T) {
	err := fmt.Errorf("record payment: %w", aggregate.ErrCurrencyMismatch)
	resp := HandleError(context.Background(), err)
	if resp.StatusCode != 422 {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
}

// A record of another company is invisible, so it must read as 404 and not as a server error.
func TestHandleError_NoRowsIs404(t *testing.T) {
	err := fmt.Errorf("failed to get account: %w", sql.ErrNoRows)
	resp := HandleError(context.Background(), err)
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
