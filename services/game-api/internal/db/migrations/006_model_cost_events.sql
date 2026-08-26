-- +goose Up
CREATE TABLE model_cost_events (
    id          TEXT PRIMARY KEY DEFAULT 'cost_' || substr(md5(random()::text), 1, 12),
    user_id     TEXT,
    campaign_id TEXT REFERENCES campaigns(id),
    turn_id     TEXT,
    use_case    TEXT NOT NULL,
    provider    TEXT NOT NULL,
    model       TEXT NOT NULL,
    input_tokens  INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    cost_usd    DOUBLE PRECISION NOT NULL DEFAULT 0,
    latency_ms  INTEGER NOT NULL DEFAULT 0,
    success     BOOLEAN NOT NULL DEFAULT TRUE,
    error_type  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cost_events_campaign ON model_cost_events(campaign_id);
CREATE INDEX idx_cost_events_use_case ON model_cost_events(use_case);
CREATE INDEX idx_cost_events_created  ON model_cost_events(created_at);

-- +goose Down
DROP TABLE IF EXISTS model_cost_events;
