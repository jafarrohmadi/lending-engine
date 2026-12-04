-- F-23 (owner decision 2026-12-04): the ledger records who caused each transaction. The user id
-- comes from the signed-in request; background jobs such as EOD leave it NULL. Existing rows have
-- no author and stay NULL.
ALTER TABLE credit_transactions ADD COLUMN IF NOT EXISTS created_by VARCHAR(50);
