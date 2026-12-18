package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type SceneRepo struct {
	db db.DBTX
}

func NewSceneRepo(pool *pgxpool.Pool) *SceneRepo {
	return &SceneRepo{db: pool}
}

func NewSceneRepoFromTx(tx db.DBTX) *SceneRepo {
	return &SceneRepo{db: tx}
}

func (r *SceneRepo) Create(ctx context.Context, s *domain.Scene) error {
	sensoryJSON, _ := json.Marshal(s.SensoryDescription)
	exitsJSON, _ := json.Marshal(s.Exits)
	clocksJSON, _ := json.Marshal(s.Clocks)
	hiddenJSON, _ := json.Marshal(s.HiddenFacts)
	visibleJSON, _ := json.Marshal(s.VisibleFacts)
	return r.db.QueryRow(ctx,
		`INSERT INTO scenes (campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		s.CampaignID, s.Title, s.Summary, sensoryJSON, exitsJSON, clocksJSON, hiddenJSON, visibleJSON,
	).Scan(&s.ID)
}

func (r *SceneRepo) CreateZone(ctx context.Context, z *domain.SceneZone) error {
	adjJSON, _ := json.Marshal(z.AdjacentZoneIDs)
	tagsJSON, _ := json.Marshal(z.Tags)
	return r.db.QueryRow(ctx,
		`INSERT INTO scene_zones (scene_id, name, description, adjacent_zone_ids, tags)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		z.SceneID, z.Name, z.Description, adjJSON, tagsJSON,
	).Scan(&z.ID)
}

func (r *SceneRepo) CreateObject(ctx context.Context, o *domain.SceneObject) error {
	tagsJSON, _ := json.Marshal(o.Tags)
	stateJSON, _ := json.Marshal(o.State)
	interJSON, _ := json.Marshal(o.Interactions)
	return r.db.QueryRow(ctx,
		`INSERT INTO scene_objects (scene_id, name, description, current_zone_id, tags, state, interactions)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		o.SceneID, o.Name, o.Description, o.CurrentZoneID, tagsJSON, stateJSON, interJSON,
	).Scan(&o.ID)
}

func (r *SceneRepo) Get(ctx context.Context, id string) (*domain.Scene, error) {
	s := &domain.Scene{}
	var sensoryJSON, exitsJSON, clocksJSON, hiddenJSON, visibleJSON []byte

	err := r.db.QueryRow(ctx,
		`SELECT id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts
		 FROM scenes WHERE id = $1`, id,
	).Scan(&s.ID, &s.CampaignID, &s.Title, &s.Summary, &sensoryJSON, &exitsJSON, &clocksJSON, &hiddenJSON, &visibleJSON)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(sensoryJSON, &s.SensoryDescription)
	json.Unmarshal(exitsJSON, &s.Exits)
	json.Unmarshal(clocksJSON, &s.Clocks)
	json.Unmarshal(hiddenJSON, &s.HiddenFacts)
	json.Unmarshal(visibleJSON, &s.VisibleFacts)

	zones, err := r.getZones(ctx, id)
	if err != nil {
		return nil, err
	}
	s.Zones = zones

	entities, err := r.getEntities(ctx, id)
	if err != nil {
		return nil, err
	}
	s.Entities = entities

	objects, err := r.getObjects(ctx, id)
	if err != nil {
		return nil, err
	}
	s.Objects = objects

	return s, nil
}

// startingScene is where campaign $1 opens: the scene its first character
// started in.
const startingScene = `(SELECT initial->>'scene_id' FROM characters WHERE campaign_id = $1 ORDER BY created_at, id LIMIT 1)`

// ListByCampaign lists the opening scene first, then the rest by title.
func (r *SceneRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.Scene, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, title, summary FROM scenes WHERE campaign_id = $1 ORDER BY (id = `+startingScene+`) DESC NULLS LAST, title`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scenes []domain.Scene
	for rows.Next() {
		s := domain.Scene{}
		if err := rows.Scan(&s.ID, &s.CampaignID, &s.Title, &s.Summary); err != nil {
			return nil, err
		}
		zones, _ := r.getZones(ctx, s.ID)
		s.Zones = zones
		scenes = append(scenes, s)
	}
	return scenes, rows.Err()
}

func (r *SceneRepo) Update(ctx context.Context, s *domain.Scene) error {
	sensoryJSON, _ := json.Marshal(s.SensoryDescription)
	exitsJSON, _ := json.Marshal(s.Exits)
	clocksJSON, _ := json.Marshal(s.Clocks)
	hiddenJSON, _ := json.Marshal(s.HiddenFacts)
	visibleJSON, _ := json.Marshal(s.VisibleFacts)
	_, err := r.db.Exec(ctx,
		`UPDATE scenes SET sensory=$1, exits=$2, clocks=$3, hidden_facts=$4, visible_facts=$5 WHERE id=$6`,
		sensoryJSON, exitsJSON, clocksJSON, hiddenJSON, visibleJSON, s.ID,
	)
	if err != nil {
		return err
	}
	// Zones can be created mid-scene (new positions), which also links them
	// to existing zones.
	for _, z := range s.Zones {
		adj, tags := z.AdjacentZoneIDs, z.Tags
		if adj == nil {
			adj = []string{}
		}
		if tags == nil {
			tags = []string{}
		}
		adjJSON, _ := json.Marshal(adj)
		tagsJSON, _ := json.Marshal(tags)
		if _, err := r.db.Exec(ctx,
			`INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (id) DO UPDATE SET adjacent_zone_ids = EXCLUDED.adjacent_zone_ids`,
			z.ID, s.ID, z.Name, z.Description, adjJSON, tagsJSON,
		); err != nil {
			return fmt.Errorf("save zone %s: %w", z.ID, err)
		}
	}
	return nil
}

func (r *SceneRepo) getZones(ctx context.Context, sceneID string) ([]domain.SceneZone, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, scene_id, name, description, adjacent_zone_ids, tags FROM scene_zones WHERE scene_id = $1`, sceneID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zones []domain.SceneZone
	for rows.Next() {
		z := domain.SceneZone{}
		var adjJSON, tagsJSON []byte
		if err := rows.Scan(&z.ID, &z.SceneID, &z.Name, &z.Description, &adjJSON, &tagsJSON); err != nil {
			return nil, err
		}
		json.Unmarshal(adjJSON, &z.AdjacentZoneIDs)
		json.Unmarshal(tagsJSON, &z.Tags)
		zones = append(zones, z)
	}
	return zones, rows.Err()
}

func (r *SceneRepo) getEntities(ctx context.Context, sceneID string) ([]domain.Entity, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, scene_id, name, kind, description, disposition, current_zone_id,
		        stats, hp_current, hp_max, visible, known_to_player,
		        dialogue_style, goals, secrets, conditions, tactics
		 FROM entities WHERE scene_id = $1`, sceneID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entities []domain.Entity
	for rows.Next() {
		e := domain.Entity{}
		var statsJSON, goalsJSON, secretsJSON, condJSON, tacticsJSON []byte
		var hpCurrent, hpMax *int
		if err := rows.Scan(
			&e.ID, &e.SceneID, &e.Name, &e.Kind, &e.Description, &e.Disposition, &e.CurrentZoneID,
			&statsJSON, &hpCurrent, &hpMax, &e.Visible, &e.KnownToPlayer,
			&e.DialogueStyle, &goalsJSON, &secretsJSON, &condJSON, &tacticsJSON,
		); err != nil {
			return nil, err
		}
		if statsJSON != nil {
			e.Stats = &domain.MinimalStats{}
			json.Unmarshal(statsJSON, e.Stats)
		}
		if hpCurrent != nil && hpMax != nil {
			e.HP = &domain.HitPoints{Current: *hpCurrent, Max: *hpMax}
		}
		json.Unmarshal(goalsJSON, &e.Goals)
		json.Unmarshal(secretsJSON, &e.Secrets)
		json.Unmarshal(condJSON, &e.Conditions)
		if tacticsJSON != nil {
			e.Tactics = &domain.EnemyTactic{}
			json.Unmarshal(tacticsJSON, e.Tactics)
		}
		entities = append(entities, e)
	}
	return entities, rows.Err()
}

func (r *SceneRepo) getObjects(ctx context.Context, sceneID string) ([]domain.SceneObject, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, scene_id, name, description, current_zone_id, tags, state, interactions
		 FROM scene_objects WHERE scene_id = $1`, sceneID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var objects []domain.SceneObject
	for rows.Next() {
		o := domain.SceneObject{}
		var tagsJSON, stateJSON, interJSON []byte
		if err := rows.Scan(&o.ID, &o.SceneID, &o.Name, &o.Description, &o.CurrentZoneID, &tagsJSON, &stateJSON, &interJSON); err != nil {
			return nil, err
		}
		json.Unmarshal(tagsJSON, &o.Tags)
		json.Unmarshal(stateJSON, &o.State)
		json.Unmarshal(interJSON, &o.Interactions)
		objects = append(objects, o)
	}
	return objects, rows.Err()
}
