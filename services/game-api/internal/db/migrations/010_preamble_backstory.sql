-- +goose Up
ALTER TABLE campaigns ADD COLUMN preamble TEXT NOT NULL DEFAULT '';
ALTER TABLE characters ADD COLUMN backstory TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE campaigns DROP COLUMN preamble;
ALTER TABLE characters DROP COLUMN backstory;
