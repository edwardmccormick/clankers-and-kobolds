-- +goose Up

CREATE TABLE expansion_seeds (
    id TEXT PRIMARY KEY DEFAULT 'seed_' || substr(gen_random_uuid()::text, 1, 12),
    campaign_id TEXT NOT NULL REFERENCES campaigns(id),
    kind TEXT NOT NULL,
    trigger_text TEXT NOT NULL,
    connects_to JSONB DEFAULT '{}',
    tone TEXT DEFAULT '',
    constraints JSONB DEFAULT '[]',
    used BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_expansion_seeds_campaign ON expansion_seeds(campaign_id);
CREATE INDEX idx_expansion_seeds_unused ON expansion_seeds(campaign_id) WHERE used = false;

CREATE TABLE clues (
    id TEXT PRIMARY KEY DEFAULT 'clue_' || substr(gen_random_uuid()::text, 1, 12),
    campaign_id TEXT NOT NULL REFERENCES campaigns(id),
    scene_id TEXT REFERENCES scenes(id),
    description TEXT NOT NULL,
    reveals_fact_id TEXT DEFAULT '',
    importance TEXT NOT NULL DEFAULT 'useful',
    discovery_mode TEXT NOT NULL DEFAULT 'on_inspection',
    primary_method TEXT DEFAULT '',
    backup_methods JSONB DEFAULT '[]',
    failure_outcome TEXT DEFAULT '',
    discovered BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX idx_clues_campaign ON clues(campaign_id);
CREATE INDEX idx_clues_scene ON clues(scene_id);
CREATE INDEX idx_clues_undiscovered ON clues(campaign_id) WHERE discovered = false;

-- +goose Down

DROP TABLE IF EXISTS clues;
DROP TABLE IF EXISTS expansion_seeds;
