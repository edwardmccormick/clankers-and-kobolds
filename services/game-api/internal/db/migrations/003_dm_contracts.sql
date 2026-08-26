-- +goose Up
CREATE TABLE dm_contracts (
  id               TEXT PRIMARY KEY DEFAULT generate_prefixed_id('contract'),
  campaign_id      TEXT NOT NULL REFERENCES campaigns(id),
  scene_id         TEXT NOT NULL REFERENCES scenes(id),
  scope            TEXT NOT NULL,
  expires_on       TEXT NOT NULL DEFAULT 'scene_change',
  player_prompt    TEXT NOT NULL,
  dm_response      TEXT NOT NULL,
  proposed_checks  JSONB NOT NULL DEFAULT '[]',
  constraints      JSONB NOT NULL DEFAULT '[]',
  caveats          JSONB NOT NULL DEFAULT '[]',
  active           BOOLEAN NOT NULL DEFAULT TRUE,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_dm_contracts_active ON dm_contracts (campaign_id, scene_id) WHERE active = TRUE;

-- +goose Down
DROP TABLE IF EXISTS dm_contracts;
