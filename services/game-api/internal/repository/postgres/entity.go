package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type EntityRepo struct {
	db db.DBTX
}

func NewEntityRepo(pool *pgxpool.Pool) *EntityRepo {
	return &EntityRepo{db: pool}
}

func NewEntityRepoFromTx(tx db.DBTX) *EntityRepo {
	return &EntityRepo{db: tx}
}

func (r *EntityRepo) Create(ctx context.Context, e *domain.Entity) error {
	var statsJSON, tacticsJSON []byte
	if e.Stats != nil {
		statsJSON, _ = json.Marshal(e.Stats)
	}
	if e.Tactics != nil {
		tacticsJSON, _ = json.Marshal(e.Tactics)
	}
	goalsJSON, _ := json.Marshal(e.Goals)
	secretsJSON, _ := json.Marshal(e.Secrets)
	condJSON, _ := json.Marshal(e.Conditions)
	var hpCur, hpMx *int
	if e.HP != nil {
		hpCur = &e.HP.Current
		hpMx = &e.HP.Max
	}
	return r.db.QueryRow(ctx,
		`INSERT INTO entities (scene_id, name, kind, description, disposition, current_zone_id,
		 stats, hp_current, hp_max, visible, known_to_player, dialogue_style, goals, secrets, conditions, tactics)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id`,
		e.SceneID, e.Name, e.Kind, e.Description, e.Disposition, e.CurrentZoneID,
		statsJSON, hpCur, hpMx, e.Visible, e.KnownToPlayer,
		e.DialogueStyle, goalsJSON, secretsJSON, condJSON, tacticsJSON,
	).Scan(&e.ID)
}

func (r *EntityRepo) Get(ctx context.Context, id string) (*domain.Entity, error) {
	e := &domain.Entity{}
	var statsJSON, goalsJSON, secretsJSON, condJSON, tacticsJSON []byte
	var hpCurrent, hpMax *int

	err := r.db.QueryRow(ctx,
		`SELECT id, scene_id, name, kind, description, disposition, current_zone_id,
		        stats, hp_current, hp_max, visible, known_to_player,
		        dialogue_style, goals, secrets, conditions, tactics
		 FROM entities WHERE id = $1`, id,
	).Scan(
		&e.ID, &e.SceneID, &e.Name, &e.Kind, &e.Description, &e.Disposition, &e.CurrentZoneID,
		&statsJSON, &hpCurrent, &hpMax, &e.Visible, &e.KnownToPlayer,
		&e.DialogueStyle, &goalsJSON, &secretsJSON, &condJSON, &tacticsJSON,
	)
	if err != nil {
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
	return e, nil
}

func (r *EntityRepo) ListByScene(ctx context.Context, sceneID string) ([]domain.Entity, error) {
	// Delegated to SceneRepo.getEntities for the full scene load.
	// This standalone method is for when you need entities without the full scene.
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
		var hpCur, hpMx *int
		if err := rows.Scan(
			&e.ID, &e.SceneID, &e.Name, &e.Kind, &e.Description, &e.Disposition, &e.CurrentZoneID,
			&statsJSON, &hpCur, &hpMx, &e.Visible, &e.KnownToPlayer,
			&e.DialogueStyle, &goalsJSON, &secretsJSON, &condJSON, &tacticsJSON,
		); err != nil {
			return nil, err
		}
		if statsJSON != nil {
			e.Stats = &domain.MinimalStats{}
			json.Unmarshal(statsJSON, e.Stats)
		}
		if hpCur != nil && hpMx != nil {
			e.HP = &domain.HitPoints{Current: *hpCur, Max: *hpMx}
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

func (r *EntityRepo) Update(ctx context.Context, e *domain.Entity) error {
	condJSON, _ := json.Marshal(e.Conditions)
	var hpCur, hpMx *int
	if e.HP != nil {
		hpCur = &e.HP.Current
		hpMx = &e.HP.Max
	}
	_, err := r.db.Exec(ctx,
		`UPDATE entities SET disposition=$1, current_zone_id=$2, hp_current=$3, hp_max=$4,
		 conditions=$5, visible=$6, known_to_player=$7 WHERE id=$8`,
		e.Disposition, e.CurrentZoneID, hpCur, hpMx, condJSON, e.Visible, e.KnownToPlayer, e.ID,
	)
	return err
}
