-- Idempotency keys: remembers the response of every mutating request so a retry with the same
-- X-Idempotency-Key is answered from here instead of running again.
CREATE TABLE IF NOT EXISTS idempotency_keys (
    company_id VARCHAR(50) NOT NULL,
    idem_key VARCHAR(255) NOT NULL,
    request_hash VARCHAR(64) NOT NULL,
    method VARCHAR(10) NOT NULL,
    path VARCHAR(500) NOT NULL,
    state VARCHAR(20) NOT NULL,
    response_status INT,
    response_body BYTEA,
    response_content_type VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP WITH TIME ZONE,
    PRIMARY KEY (company_id, idem_key)
);
CREATE INDEX IF NOT EXISTS idx_idempotency_keys_created_at ON idempotency_keys (created_at);

-- Second guard at the payment level: one payment per (company, idempotency key).
-- Payments recorded before idempotency was enforced may already contain repeated keys. They are
-- never deleted or edited here. If any exist, the index is skipped and they are listed in the
-- migration output so they can be reviewed by hand; new requests are still protected by the
-- idempotency_keys table above.
DO $$
DECLARE
    dup_count INT;
BEGIN
    SELECT COUNT(*) INTO dup_count FROM (
        SELECT company_id, idempotency_key
        FROM payments
        WHERE idempotency_key IS NOT NULL AND idempotency_key <> ''
        GROUP BY company_id, idempotency_key
        HAVING COUNT(*) > 1
    ) d;

    IF dup_count = 0 THEN
        CREATE UNIQUE INDEX IF NOT EXISTS uq_payments_company_idempotency_key
            ON payments (company_id, idempotency_key)
            WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';
    ELSE
        RAISE WARNING 'uq_payments_company_idempotency_key NOT created: % (company, key) pairs have more than one payment. Review them with: SELECT company_id, idempotency_key, COUNT(*) FROM payments WHERE idempotency_key <> '''' GROUP BY 1,2 HAVING COUNT(*) > 1;', dup_count;
    END IF;
END $$;
