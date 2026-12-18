-- +goose Up

-- "Restart adventure": each mutable row remembers how it started, and the
-- campaign remembers when its current run began. Turns and events from earlier
-- runs are kept (append-only log) but no longer shown or remembered.
ALTER TABLE campaigns ADD COLUMN restarted_at TIMESTAMPTZ;
ALTER TABLE scenes ADD COLUMN initial JSONB;
ALTER TABLE entities ADD COLUMN initial JSONB;
ALTER TABLE scene_objects ADD COLUMN initial JSONB;
ALTER TABLE characters ADD COLUMN initial JSONB;

-- +goose StatementBegin
CREATE FUNCTION capture_initial() RETURNS trigger AS $$
BEGIN
  NEW.initial := to_jsonb(NEW) - 'initial';
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER scenes_initial BEFORE INSERT ON scenes FOR EACH ROW EXECUTE FUNCTION capture_initial();
CREATE TRIGGER entities_initial BEFORE INSERT ON entities FOR EACH ROW EXECUTE FUNCTION capture_initial();
CREATE TRIGGER scene_objects_initial BEFORE INSERT ON scene_objects FOR EACH ROW EXECUTE FUNCTION capture_initial();
CREATE TRIGGER characters_initial BEFORE INSERT ON characters FOR EACH ROW EXECUTE FUNCTION capture_initial();

-- Existing campaigns may already have been played. Work back to the start from
-- the event log where it has an answer; otherwise take the row as it is.
UPDATE scenes s SET initial = to_jsonb(s) - 'initial';
UPDATE scene_objects o SET initial = to_jsonb(o) - 'initial';

UPDATE entities e SET initial = (to_jsonb(e) - 'initial') || jsonb_build_object(
  'hp_current', COALESCE(
    (SELECT (ev.before_val->>'hp')::int FROM state_events ev
     WHERE ev.entity_id = e.id AND ev.type = 'hp_changed' AND ev.before_val->>'hp' ~ '^[0-9]+$'
     ORDER BY ev.created_at LIMIT 1),
    e.hp_current),
  'disposition', COALESCE(
    (SELECT ev.before_val->>'disposition' FROM state_events ev
     WHERE ev.entity_id = e.id AND ev.type = 'npc_disposition_changed'
     ORDER BY ev.created_at LIMIT 1),
    CASE WHEN e.disposition <> 'dead' THEN e.disposition WHEN e.kind = 'enemy' THEN 'hostile' ELSE 'neutral' END),
  -- Death hides a creature the player had already met.
  'visible', e.visible OR e.known_to_player,
  'current_zone_id', CASE
    WHEN EXISTS (SELECT 1 FROM state_events ev WHERE ev.entity_id = e.id AND ev.type = 'entity_moved') THEN ''
    WHEN EXISTS (SELECT 1 FROM scene_zones z WHERE z.id = e.current_zone_id) THEN e.current_zone_id
    ELSE '' END
);

UPDATE characters c SET initial = (to_jsonb(c) - 'initial') || jsonb_build_object(
  'hp_current', c.hp_max,
  'conditions', '[]'::jsonb,
  'zone_id', '',
  'scene_id', COALESCE((SELECT t.scene_id FROM turns t WHERE t.character_id = c.id ORDER BY t.created_at LIMIT 1), c.scene_id)
);

-- +goose Down
DROP TRIGGER characters_initial ON characters;
DROP TRIGGER scene_objects_initial ON scene_objects;
DROP TRIGGER entities_initial ON entities;
DROP TRIGGER scenes_initial ON scenes;
DROP FUNCTION capture_initial;
ALTER TABLE characters DROP COLUMN initial;
ALTER TABLE scene_objects DROP COLUMN initial;
ALTER TABLE entities DROP COLUMN initial;
ALTER TABLE scenes DROP COLUMN initial;
ALTER TABLE campaigns DROP COLUMN restarted_at;
