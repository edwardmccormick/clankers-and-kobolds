-- +goose Up

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION generate_prefixed_id(prefix text) RETURNS text AS $$
BEGIN
  RETURN prefix || '_' || encode(gen_random_bytes(8), 'hex');
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TABLE campaigns (
  id         TEXT PRIMARY KEY DEFAULT generate_prefixed_id('camp'),
  title      TEXT NOT NULL,
  genre      TEXT NOT NULL DEFAULT 'fantasy',
  ruleset    TEXT NOT NULL DEFAULT 'mvp_fantasy',
  strictness TEXT NOT NULL DEFAULT 'balanced',
  tone       JSONB NOT NULL DEFAULT '{}',
  table_config JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE characters (
  id          TEXT PRIMARY KEY DEFAULT generate_prefixed_id('char'),
  campaign_id TEXT NOT NULL REFERENCES campaigns(id),
  name        TEXT NOT NULL,
  ancestry    TEXT,
  class_name  TEXT,
  level       INT NOT NULL DEFAULT 1,
  hp_current  INT NOT NULL,
  hp_max      INT NOT NULL,
  armor_class INT NOT NULL,
  attributes  JSONB NOT NULL DEFAULT '{}',
  skills      JSONB NOT NULL DEFAULT '{}',
  equipment   JSONB NOT NULL DEFAULT '[]',
  conditions  JSONB NOT NULL DEFAULT '[]',
  scene_id    TEXT,
  zone_id     TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE scenes (
  id          TEXT PRIMARY KEY DEFAULT generate_prefixed_id('scene'),
  campaign_id TEXT NOT NULL REFERENCES campaigns(id),
  title       TEXT NOT NULL,
  summary     TEXT NOT NULL DEFAULT '',
  sensory     JSONB NOT NULL DEFAULT '{}',
  exits       JSONB NOT NULL DEFAULT '[]',
  clocks      JSONB NOT NULL DEFAULT '[]',
  hidden_facts JSONB NOT NULL DEFAULT '[]',
  visible_facts JSONB NOT NULL DEFAULT '[]',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE scene_zones (
  id               TEXT PRIMARY KEY DEFAULT generate_prefixed_id('zone'),
  scene_id         TEXT NOT NULL REFERENCES scenes(id),
  name             TEXT NOT NULL,
  description      TEXT NOT NULL DEFAULT '',
  adjacent_zone_ids JSONB NOT NULL DEFAULT '[]',
  tags             JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE entities (
  id              TEXT PRIMARY KEY DEFAULT generate_prefixed_id('ent'),
  scene_id        TEXT NOT NULL REFERENCES scenes(id),
  name            TEXT NOT NULL,
  kind            TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  disposition     TEXT NOT NULL DEFAULT 'neutral',
  current_zone_id TEXT,
  stats           JSONB,
  hp_current      INT,
  hp_max          INT,
  visible         BOOLEAN NOT NULL DEFAULT TRUE,
  known_to_player BOOLEAN NOT NULL DEFAULT TRUE,
  dialogue_style  TEXT,
  goals           JSONB NOT NULL DEFAULT '[]',
  secrets         JSONB NOT NULL DEFAULT '[]',
  conditions      JSONB NOT NULL DEFAULT '[]',
  tactics         JSONB
);

CREATE TABLE scene_objects (
  id              TEXT PRIMARY KEY DEFAULT generate_prefixed_id('obj'),
  scene_id        TEXT NOT NULL REFERENCES scenes(id),
  name            TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  current_zone_id TEXT,
  tags            JSONB NOT NULL DEFAULT '[]',
  state           JSONB NOT NULL DEFAULT '{}',
  interactions    JSONB NOT NULL DEFAULT '[]'
);

CREATE TABLE turns (
  id           TEXT PRIMARY KEY DEFAULT generate_prefixed_id('turn'),
  campaign_id  TEXT NOT NULL REFERENCES campaigns(id),
  character_id TEXT NOT NULL REFERENCES characters(id),
  scene_id     TEXT NOT NULL REFERENCES scenes(id),
  say          TEXT,
  do_action    TEXT,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE messages (
  id           TEXT PRIMARY KEY DEFAULT generate_prefixed_id('msg'),
  turn_id      TEXT NOT NULL REFERENCES turns(id),
  speaker      TEXT NOT NULL,
  speaker_name TEXT,
  entity_id    TEXT,
  content      TEXT NOT NULL,
  visibility   TEXT NOT NULL DEFAULT 'player',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE roll_events (
  id         TEXT PRIMARY KEY DEFAULT generate_prefixed_id('roll'),
  turn_id    TEXT NOT NULL REFERENCES turns(id),
  formula    TEXT NOT NULL,
  rolls      JSONB NOT NULL DEFAULT '[]',
  modifier   INT NOT NULL DEFAULT 0,
  total      INT NOT NULL,
  "natural"  INT,
  visibility TEXT NOT NULL DEFAULT 'player',
  purpose    TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE state_events (
  id         TEXT PRIMARY KEY DEFAULT generate_prefixed_id('sevt'),
  turn_id    TEXT NOT NULL REFERENCES turns(id),
  type       TEXT NOT NULL,
  entity_id  TEXT,
  object_id  TEXT,
  before_val JSONB,
  after_val  JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE game_events (
  id         TEXT PRIMARY KEY DEFAULT generate_prefixed_id('evt'),
  turn_id    TEXT NOT NULL REFERENCES turns(id),
  type       TEXT NOT NULL,
  payload    JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE memory_entries (
  id          TEXT PRIMARY KEY DEFAULT generate_prefixed_id('mem'),
  campaign_id TEXT NOT NULL REFERENCES campaigns(id),
  turn_id     TEXT REFERENCES turns(id),
  type        TEXT NOT NULL,
  content     TEXT NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_characters_campaign ON characters(campaign_id);
CREATE INDEX idx_scenes_campaign ON scenes(campaign_id);
CREATE INDEX idx_scene_zones_scene ON scene_zones(scene_id);
CREATE INDEX idx_entities_scene ON entities(scene_id);
CREATE INDEX idx_scene_objects_scene ON scene_objects(scene_id);
CREATE INDEX idx_turns_campaign ON turns(campaign_id);
CREATE INDEX idx_messages_turn ON messages(turn_id);
CREATE INDEX idx_roll_events_turn ON roll_events(turn_id);
CREATE INDEX idx_state_events_turn ON state_events(turn_id);
CREATE INDEX idx_game_events_turn ON game_events(turn_id);
CREATE INDEX idx_memory_entries_campaign ON memory_entries(campaign_id);

-- +goose Down

DROP TABLE IF EXISTS memory_entries;
DROP TABLE IF EXISTS game_events;
DROP TABLE IF EXISTS state_events;
DROP TABLE IF EXISTS roll_events;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS turns;
DROP TABLE IF EXISTS scene_objects;
DROP TABLE IF EXISTS entities;
DROP TABLE IF EXISTS scene_zones;
DROP TABLE IF EXISTS scenes;
DROP TABLE IF EXISTS characters;
DROP TABLE IF EXISTS campaigns;
DROP FUNCTION IF EXISTS generate_prefixed_id;
