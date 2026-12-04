package exception

import (
	"context"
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
