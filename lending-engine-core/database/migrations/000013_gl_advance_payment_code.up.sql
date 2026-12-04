-- Overpayments held as an advance (overpayment_handling ADVANCE_PAYMENT) are owed back to the
-- borrower. They are posted Dr cash / Cr this liability account. Empty means not posted, as for
-- every other GL code.
ALTER TABLE credit_products
    ADD COLUMN IF NOT EXISTS gl_advance_payment_code VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE credit_accounts
    ADD COLUMN IF NOT EXISTS gl_advance_payment_code VARCHAR(100) NOT NULL DEFAULT '';
