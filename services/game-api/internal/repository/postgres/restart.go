package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
)

// restartSteps put every mutable row of campaign $1 back to its "initial"
// snapshot (migration 011).
var restartSteps = []string{
	// Starting a new run hides earlier turns, messages and memories.
	// clock_timestamp: NOW() is frozen at the start of the transaction.
	`UPDATE campaigns SET restarted_at = clock_timestamp() WHERE id = $1`,
	`UPDATE scenes SET sensory = initial->'sensory', exits = initial->'exits', clocks = initial->'clocks',
	        hidden_facts = initial->'hidden_facts', visible_facts = initial->'visible_facts'
	 WHERE campaign_id = $1 AND initial IS NOT NULL`,
	`UPDATE entities SET disposition = initial->>'disposition', current_zone_id = initial->>'current_zone_id',
	        hp_current = (initial->>'hp_current')::int, hp_max = (initial->>'hp_max')::int,
	        visible = (initial->>'visible')::boolean, known_to_player = (initial->>'known_to_player')::boolean,
	        conditions = initial->'conditions'
	 WHERE initial IS NOT NULL AND scene_id IN (SELECT id FROM scenes WHERE campaign_id = $1)`,
	`UPDATE scene_objects SET current_zone_id = initial->>'current_zone_id', tags = initial->'tags',
	        state = initial->'state', interactions = initial->'interactions'
	 WHERE initial IS NOT NULL AND scene_id IN (SELECT id FROM scenes WHERE campaign_id = $1)`,
	`UPDATE characters SET level = (initial->>'level')::int, hp_current = (initial->>'hp_current')::int,
	        hp_max = (initial->>'hp_max')::int, armor_class = (initial->>'armor_class')::int,
	        attributes = initial->'attributes', skills = initial->'skills', equipment = initial->'equipment',
	        conditions = initial->'conditions', scene_id = initial->>'scene_id', zone_id = initial->>'zone_id'
	 WHERE campaign_id = $1 AND initial IS NOT NULL`,
	// Characters added after the adventure was made may have joined partway
	// through; they go back to the opening scene. Its own characters (made in
	// the same transaction, so at the same time) keep their own starting spots.
	`UPDATE characters ch SET scene_id = s.start, zone_id = ''
	 FROM campaigns c, (SELECT ` + startingScene + ` AS start) s
	 WHERE ch.campaign_id = $1 AND c.id = $1 AND ch.created_at > c.created_at
	   AND s.start IS NOT NULL AND ch.scene_id <> s.start`,
	// Positions invented during play, and links to them.
	`DELETE FROM scene_zones WHERE id LIKE 'zone\_dynamic\_%' AND scene_id IN (SELECT id FROM scenes WHERE campaign_id = $1)`,
	`UPDATE scene_zones z SET adjacent_zone_ids = (
	        SELECT COALESCE(jsonb_agg(a ORDER BY n), '[]') FROM jsonb_array_elements_text(z.adjacent_zone_ids) WITH ORDINALITY AS t(a, n)
	        WHERE a NOT LIKE 'zone\_dynamic\_%')
	 WHERE jsonb_typeof(z.adjacent_zone_ids) = 'array' AND z.scene_id IN (SELECT id FROM scenes WHERE campaign_id = $1)`,
	`UPDATE dm_contracts SET active = FALSE WHERE campaign_id = $1 AND active`,
	`UPDATE clues SET discovered = FALSE WHERE campaign_id = $1 AND discovered`,
	`UPDATE expansion_seeds SET used = FALSE WHERE campaign_id = $1 AND used`,
}

// Restart puts the campaign's world and all its characters back to the start,
// in one transaction.
func (r *CampaignRepo) Restart(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error { return restartCampaign(ctx, tx, id) })
}

func restartCampaign(ctx context.Context, tx db.DBTX, id string) error {
	for i, q := range restartSteps {
		if _, err := tx.Exec(ctx, q, id); err != nil {
			return fmt.Errorf("restart campaign, step %d: %w", i+1, err)
		}
	}
	return nil
}
