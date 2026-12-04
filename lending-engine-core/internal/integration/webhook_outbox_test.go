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

// The sender gives up after the maximum number of failed attempts, and takes over rows that a
// crashed sender left in PROCESSING. Before, such rows were never picked up again.
func TestWebhookOutbox_GivesUpAndRecoversStuckRows(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	coreRepo := repository.NewOutboxRepository(db)
	ids := seedOutbox(t, coreRepo, 4)
	exhausted, stale, fresh, retryable := ids[0], ids[1], ids[2], ids[3]

	mustExec := func(q string, args ...interface{}) {
		t.Helper()
		_, err := db.Exec(q, args...)
		require.NoError(t, err)
	}
	mustExec(`UPDATE outbox_events SET status='FAILED', retry_count=$2, next_retry_at=NOW() - interval '1 minute' WHERE id=$1`, exhausted, moduleRepo.WebhookMaxAttempts)
	mustExec(`UPDATE outbox_events SET status='PROCESSING', updated_at=NOW() - interval '1 hour' WHERE id=$1`, stale)
	mustExec(`UPDATE outbox_events SET status='PROCESSING', updated_at=NOW() WHERE id=$1`, fresh)
	mustExec(`UPDATE outbox_events SET status='FAILED', retry_count=$2, next_retry_at=NOW() - interval '1 minute' WHERE id=$1`, retryable, moduleRepo.WebhookMaxAttempts-1)

	tx, err := db.BeginTxx(context.Background(), nil)
	require.NoError(t, err)
	defer tx.Rollback()

	events, err := moduleRepo.NewOutboxRepository(tx).ListPendingEvents(context.Background(), 10)
	require.NoError(t, err)
	var got []string
	for _, e := range events {
		got = append(got, e.ID)
	}
	require.ElementsMatch(t, []string{stale, retryable}, got)
}
