-- Persisted card drawdowns (authorize, then settle). Before this, settlement accepted any
-- drawdown id and amount, so a card could be settled without authorization, beyond its
-- limit, and more than once.
CREATE TABLE IF NOT EXISTS credit_drawdowns (
    id VARCHAR(50) PRIMARY KEY,
    company_id VARCHAR(50) NOT NULL REFERENCES companies(id),
    account_id VARCHAR(50) NOT NULL REFERENCES credit_accounts(id),
    amount DECIMAL(20, 4) NOT NULL,
    settled_amount DECIMAL(20, 4),
    status VARCHAR(30) NOT NULL,
    transaction_id VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    settled_at TIMESTAMP WITH TIME ZONE,
    CONSTRAINT chk_credit_drawdowns_amount_positive CHECK (amount > 0)
);
CREATE INDEX IF NOT EXISTS idx_credit_drawdowns_account ON credit_drawdowns (company_id, account_id, status);
