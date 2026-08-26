package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ClueRepo struct {
	db db.DBTX
}

func NewClueRepo(pool *pgxpool.Pool) *ClueRepo {
	return &ClueRepo{db: pool}
}

func (r *ClueRepo) Create(ctx context.Context, c *domain.Clue) error {
	backupJSON, _ := json.Marshal(c.BackupMethods)

	return r.db.QueryRow(ctx,
		`INSERT INTO clues (campaign_id, scene_id, description, reveals_fact_id, importance, discovery_mode, primary_method, backup_methods, failure_outcome)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id, created_at`,
		c.CampaignID, c.SceneID, c.Description, c.RevealsFactID, c.Importance, c.DiscoveryMode,
		c.PrimaryMethod, backupJSON, c.FailureOutcome,
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *ClueRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.Clue, error) {
	return r.queryClues(ctx,
		`SELECT id, campaign_id, scene_id, description, reveals_fact_id, importance, discovery_mode, primary_method, backup_methods, failure_outcome, discovered, created_at
		 FROM clues WHERE campaign_id = $1 ORDER BY created_at`, campaignID)
}

func (r *ClueRepo) ListByScene(ctx context.Context, sceneID string) ([]domain.Clue, error) {
	return r.queryClues(ctx,
		`SELECT id, campaign_id, scene_id, description, reveals_fact_id, importance, discovery_mode, primary_method, backup_methods, failure_outcome, discovered, created_at
		 FROM clues WHERE scene_id = $1 ORDER BY created_at`, sceneID)
}

func (r *ClueRepo) ListUndiscovered(ctx context.Context, campaignID string) ([]domain.Clue, error) {
	return r.queryClues(ctx,
		`SELECT id, campaign_id, scene_id, description, reveals_fact_id, importance, discovery_mode, primary_method, backup_methods, failure_outcome, discovered, created_at
		 FROM clues WHERE campaign_id = $1 AND discovered = false ORDER BY created_at`, campaignID)
}

func (r *ClueRepo) MarkDiscovered(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE clues SET discovered = true WHERE id = $1`, id)
	return err
}

func (r *ClueRepo) queryClues(ctx context.Context, query string, args ...any) ([]domain.Clue, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query clues: %w", err)
	}
	defer rows.Close()

	var clues []domain.Clue
	for rows.Next() {
		var c domain.Clue
		var backupJSON []byte
		if err := rows.Scan(&c.ID, &c.CampaignID, &c.SceneID, &c.Description, &c.RevealsFactID,
			&c.Importance, &c.DiscoveryMode, &c.PrimaryMethod, &backupJSON, &c.FailureOutcome,
			&c.Discovered, &c.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(backupJSON, &c.BackupMethods)
		clues = append(clues, c)
	}
	return clues, nil
}
