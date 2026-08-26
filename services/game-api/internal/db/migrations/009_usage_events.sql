-- +goose Up
CREATE TABLE usage_events (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id),
    campaign_id TEXT REFERENCES campaigns(id),
    event_type  TEXT NOT NULL,
    quantity    INTEGER NOT NULL DEFAULT 1,
    cost_class  TEXT NOT NULL DEFAULT '',
    cost_usd    NUMERIC(10,6) NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_usage_events_user_day ON usage_events (user_id, event_type, created_at);
CREATE INDEX idx_usage_events_user_month ON usage_events (user_id, event_type, ((created_at AT TIME ZONE 'UTC')::date));

-- +goose Down
DROP TABLE IF EXISTS usage_events;
