DROP INDEX IF EXISTS idx_outbox_events_broker_pending;
ALTER TABLE outbox_events
    DROP COLUMN IF EXISTS broker_last_error,
    DROP COLUMN IF EXISTS broker_next_retry_at,
    DROP COLUMN IF EXISTS broker_attempts,
    DROP COLUMN IF EXISTS broker_claimed_at,
    DROP COLUMN IF EXISTS broker_published_at;
