-- Two consumers read outbox_events: the RabbitMQ relay and the webhook sender. They shared one
-- status column, so whichever got a row first marked it PROCESSED and the other never saw it:
-- with only the HTTP process deployed, every event was "relayed" to an exchange nobody listens
-- to and no webhook was ever sent. The relay now keeps its own delivery state.
ALTER TABLE outbox_events
    ADD COLUMN IF NOT EXISTS broker_published_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS broker_claimed_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS broker_attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS broker_next_retry_at TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS broker_last_error TEXT;

-- Rows the old relay had already handled count as published. Rows that were never touched stay
-- NULL, so the relay will publish them.
UPDATE outbox_events SET broker_published_at = updated_at
WHERE status IN ('PROCESSED', 'COMPLETED') AND broker_published_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_outbox_events_broker_pending
    ON outbox_events (created_at) WHERE broker_published_at IS NULL;
