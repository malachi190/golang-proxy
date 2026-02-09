-- +goose Up
-- +goose StatementBegin

-- Proxies (gateway configurations)
CREATE TABLE proxies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    target_url VARCHAR(500) NOT NULL,
    cost_per_request_kobo INTEGER NOT NULL DEFAULT 1,
    rate_limit_rps INTEGER NOT NULL DEFAULT 10,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- API Keys (consumer authentication)
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    proxy_id UUID NOT NULL REFERENCES proxies(id) ON DELETE CASCADE,
    key_hash VARCHAR(255) UNIQUE NOT NULL,  -- scrypt/bcrypt hash
    key_prefix VARCHAR(20) NOT NULL,  -- First 8 chars for display
    name VARCHAR(100),  -- User-defined label
    is_active BOOLEAN NOT NULL DEFAULT true,
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Request logs 
CREATE TABLE request_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    proxy_id UUID NOT NULL REFERENCES proxies(id) ON DELETE CASCADE,
    api_key_id UUID REFERENCES api_keys(id) ON DELETE SET NULL,
    credits_deducted_cents INTEGER NOT NULL DEFAULT 0,
    request_method VARCHAR(10) NOT NULL,
    request_path VARCHAR(500) NOT NULL,
    response_status INTEGER,
    duration_ms INTEGER,
    ip_address INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Webhook event tracking (Stripe idempotency)
CREATE TABLE webhook_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    provider VARCHAR(20) NOT NULL DEFAULT 'stripe',  -- extensible for future
    event_id VARCHAR(255) UNIQUE NOT NULL,  -- Stripe event ID
    event_type VARCHAR(100) NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    payload_hash VARCHAR(64)  -- Optional integrity check
);

-- Indexes
CREATE INDEX idx_proxies_owner_id ON proxies(owner_id);
CREATE INDEX idx_proxies_active ON proxies(is_active) WHERE is_active = true;
CREATE INDEX idx_api_keys_proxy_id ON api_keys(proxy_id);
CREATE INDEX idx_api_keys_hash ON api_keys(key_hash);
CREATE INDEX idx_request_logs_proxy_id ON request_logs(proxy_id);
CREATE INDEX idx_request_logs_api_key_id ON request_logs(api_key_id);
CREATE INDEX idx_request_logs_created_at ON request_logs(created_at DESC);
CREATE INDEX idx_webhook_events_event_id ON webhook_events(event_id);

-- Trigger for proxies updated_at
CREATE TRIGGER update_proxies_updated_at 
    BEFORE UPDATE ON proxies 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS update_proxies_updated_at ON proxies;
DROP TABLE IF EXISTS webhook_events;
DROP TABLE IF EXISTS request_logs;
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS proxies;
-- +goose StatementEnd
