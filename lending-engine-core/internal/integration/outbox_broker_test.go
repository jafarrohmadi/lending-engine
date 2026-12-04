//go:build integration

package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/crediq/core/internal/pkg/core-engine/repository"
	"github.com/stretchr/testify/require"
)

func seedOutbox(t *testing.T, repo repository.OutboxRepository, n int) []string {
	t.Helper()
	var ids []string
	for i := 0; i < n; i++ {
		e := repository.BuildOutboxEvent("co-a", repository.OutboxAggregateAccount, "acc", repository.OutboxEventPaymentCompleted, `{"n":1}`)
		e.CreatedAt = time.Now().Add(time.Duration(i) * time.Millisecond)
		require.NoError(t, repo.Create(context.Background(), e))
		ids = append(ids, e.ID)
	}
	return ids
}

// Two relays running together must never publish the same event.
func TestOutbox_ConcurrentRelaysClaimDisjointEvents(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	repo := repository.NewOutboxRepository(db)
	ids := seedOutbox(t, repo, 40)

	var mu sync.Mutex
	seen := map[string]int{}
	var wg sync.WaitGroup
	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				got, err := repo.ClaimForBroker(context.Background(), 5, 10, 5*time.Minute)
				require.NoError(t, err)
				if len(got) == 0 {
					return
				}
				mu.Lock()
				for _, e := range got {
					seen[e.ID]++
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	require.Len(t, seen, len(ids), "every event is claimed")
	for id, n := range seen {
		require.Equal(t, 1, n, "event %s was claimed by more than one relay", id)
	}
}

func TestOutbox_PublishedEventsAreNotClaimedAgain_FailedOnesBackOff(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	repo := repository.NewOutboxRepository(db)
	ctx := context.Background()
	ids := seedOutbox(t, repo, 3)

	got, err := repo.ClaimForBroker(ctx, 10, 10, 5*time.Minute)
	require.NoError(t, err)
	require.Len(t, got, 3)

	require.NoError(t, repo.MarkPublished(ctx, ids[0]))
	require.NoError(t, repo.MarkPublishFailed(ctx, ids[1], time.Now().Add(time.Hour), "broker down"))
	// ids[2] stays claimed and unfinished.

	again, err := repo.ClaimForBroker(ctx, 10, 10, 5*time.Minute)
	require.NoError(t, err)
	require.Empty(t, again, "published, backing-off and freshly claimed events are not handed out")

	// The failed one becomes due; the claimed one is taken over once its claim is stale.
	_, err = db.Exec(`UPDATE outbox_events SET broker_next_retry_at = now() - interval '1 second' WHERE id = $1`, ids[1])
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE outbox_events SET broker_claimed_at = now() - interval '10 minutes' WHERE id = $1`, ids[2])
	require.NoError(t, err)
	due, err := repo.ClaimForBroker(ctx, 10, 10, 5*time.Minute)
	require.NoError(t, err)
	require.Len(t, due, 2)
	require.Equal(t, 1, due[0].BrokerAttempts+due[1].BrokerAttempts, "the failure was counted")
}

func TestOutbox_GivesUpAfterMaxAttempts(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	repo := repository.NewOutboxRepository(db)
	ctx := context.Background()
	id := seedOutbox(t, repo, 1)[0]

	for i := 0; i < 3; i++ {
		_, err := repo.ClaimForBroker(ctx, 1, 3, time.Minute)
		require.NoError(t, err)
		require.NoError(t, repo.MarkPublishFailed(ctx, id, time.Now().Add(-time.Second), "still down"))
	}
	got, err := repo.ClaimForBroker(ctx, 1, 3, time.Minute)
	require.NoError(t, err)
	require.Empty(t, got, "after the maximum attempts the event is left for an operator")

	var attempts int
	var lastErr string
	require.NoError(t, db.QueryRow(`SELECT broker_attempts, broker_last_error FROM outbox_events WHERE id = $1`, id).Scan(&attempts, &lastErr))
	require.Equal(t, 3, attempts)
	require.Equal(t, "still down", lastErr)
}

// Delivery to the broker no longer hides events from the webhook sender.
func TestOutbox_BrokerPublishLeavesWebhookStatusAlone(t *testing.T) {
	db := newTestDB(t)
	seedCompanyAndProduct(t, db, "co-a")
	repo := repository.NewOutboxRepository(db)
	id := seedOutbox(t, repo, 1)[0]

	_, err := repo.ClaimForBroker(context.Background(), 1, 10, time.Minute)
	require.NoError(t, err)
	require.NoError(t, repo.MarkPublished(context.Background(), id))

	var status string
	require.NoError(t, db.Get(&status, `SELECT status FROM outbox_events WHERE id = $1`, id))
	require.Equal(t, "PENDING", status, "the webhook sender must still see the event as pending")
}
