//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/crediq/core/internal/pkg/core-engine/repository"
	moduleRepo "github.com/crediq/core/internal/pkg/module/repository"
	"github.com/stretchr/testify/require"
)

// The webhook sender reads outbox_events with SELECT *. Its row type was missing updated_at, so the
// query failed on every run and no webhook was ever sent.
func TestWebhookOutbox_CanReadPendingEventsFromTheRealTable(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	coreRepo := repository.NewOutboxRepository(db)
	seedOutbox(t, coreRepo, 2)

	tx, err := db.BeginTxx(context.Background(), nil)
	require.NoError(t, err)
	defer tx.Rollback()

	events, err := moduleRepo.NewOutboxRepository(tx).ListPendingEvents(context.Background(), 10)
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "co-a", events[0].CompanyID)
	require.False(t, events[0].UpdatedAt.IsZero())
}
