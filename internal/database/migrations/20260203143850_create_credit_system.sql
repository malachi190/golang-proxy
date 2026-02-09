-- +goose Up
-- +goose StatementBegin

-- Credit accounts (denormalized balance cache + optimistic locking)
CREATE TABLE credit_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance_kobo INTEGER NOT NULL DEFAULT 0,
    version INTEGER NOT NULL DEFAULT 1,  -- Optimistic locking
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id)
);

-- Immutable ledger entries (source of truth)
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID NOT NULL REFERENCES credit_accounts(id) ON DELETE CASCADE,
    amount_kobo INTEGER NOT NULL,  -- Positive = credit, Negative = debit
    entry_type VARCHAR(20) NOT NULL CHECK (entry_type IN ('top_up', 'usage', 'refund', 'adjustment')),
    reference_id VARCHAR(255),  -- Stripe invoice ID or request ID
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT non_zero_amount CHECK (amount_kobo != 0)
);

-- Stripe purchase tracking (idempotency + audit)
CREATE TABLE credit_purchases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID NOT NULL REFERENCES credit_accounts(id) ON DELETE CASCADE,
    stripe_checkout_session_id VARCHAR(255) UNIQUE,
    stripe_payment_intent_id VARCHAR(255) UNIQUE,
    amount_paid_kobo INTEGER NOT NULL,  -- NGN paid
    credits_granted_kobo INTEGER NOT NULL,  -- Credits added to account
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

-- Indexes for performance
CREATE INDEX idx_credit_accounts_user_id ON credit_accounts(user_id);
CREATE INDEX idx_transactions_account_id_created ON transactions(account_id, created_at DESC);
CREATE INDEX idx_transactions_reference ON transactions(reference_id);
CREATE INDEX idx_credit_purchases_account ON credit_purchases(account_id);
CREATE INDEX idx_credit_purchases_session ON credit_purchases(stripe_checkout_session_id);

-- Trigger to auto-update updated_at on credit_accounts
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_credit_accounts_updated_at 
    BEFORE UPDATE ON credit_accounts 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS update_credit_accounts_updated_at ON credit_accounts;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS credit_purchases;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS credit_accounts;
-- +goose StatementEnd
