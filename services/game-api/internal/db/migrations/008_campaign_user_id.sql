-- +goose Up
ALTER TABLE campaigns ADD COLUMN user_id UUID REFERENCES users(id);
CREATE INDEX idx_campaigns_user_id ON campaigns (user_id);

-- +goose Down
DROP INDEX idx_campaigns_user_id;
ALTER TABLE campaigns DROP COLUMN user_id;
