-- F-42: statement accounts snapshot the product's minimum_payment_percentage (a fraction, 0.10 is
-- 10%), like every other product term. Existing accounts keep the 10% they were billed with.
ALTER TABLE credit_accounts
    ADD COLUMN IF NOT EXISTS minimum_payment_percentage DECIMAL(10, 4) NOT NULL DEFAULT 0.1000;
