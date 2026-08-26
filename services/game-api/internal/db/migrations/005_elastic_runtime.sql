-- +goose Up

CREATE TABLE interest_signals (
    id TEXT PRIMARY KEY DEFAULT 'int_' || substr(gen_random_uuid()::text, 1, 12),
    campaign_id TEXT NOT NULL REFERENCES campaigns(id),
    target_type TEXT NOT NULL,
    target_id TEXT NOT NULL,
    strength INTEGER DEFAULT 1,
    reason TEXT DEFAULT '',
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_interest_campaign ON interest_signals(campaign_id);
CREATE INDEX idx_interest_target ON interest_signals(campaign_id, target_type, target_id);

CREATE TABLE prep_cards (
    id TEXT PRIMARY KEY DEFAULT 'prep_' || substr(gen_random_uuid()::text, 1, 12),
    campaign_id TEXT NOT NULL REFERENCES campaigns(id),
    title TEXT NOT NULL,
    use_when TEXT DEFAULT '',
    summary TEXT DEFAULT '',
    connects_to JSONB DEFAULT '[]',
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_prep_campaign ON prep_cards(campaign_id);

-- +goose Down

DROP TABLE IF EXISTS prep_cards;
DROP TABLE IF EXISTS interest_signals;
