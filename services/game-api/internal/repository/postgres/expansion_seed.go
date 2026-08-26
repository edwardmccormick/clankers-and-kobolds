package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ExpansionSeedRepo struct {
	db db.DBTX
}

func NewExpansionSeedRepo(pool *pgxpool.Pool) *ExpansionSeedRepo {
	return &ExpansionSeedRepo{db: pool}
}

func (r *ExpansionSeedRepo) Create(ctx context.Context, s *domain.ExpansionSeed) error {
	connectsJSON, _ := json.Marshal(s.ConnectsTo)
	constraintsJSON, _ := json.Marshal(s.Constraints)

	return r.db.QueryRow(ctx,
		`INSERT INTO expansion_seeds (campaign_id, kind, trigger_text, connects_to, tone, constraints)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		s.CampaignID, s.Kind, s.Trigger, connectsJSON, s.Tone, constraintsJSON,
	).Scan(&s.ID, &s.CreatedAt)
}

func (r *ExpansionSeedRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.ExpansionSeed, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, kind, trigger_text, connects_to, tone, constraints, used, created_at
		 FROM expansion_seeds WHERE campaign_id = $1 ORDER BY created_at`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list expansion seeds: %w", err)
	}
	defer rows.Close()

	var seeds []domain.ExpansionSeed
	for rows.Next() {
		var s domain.ExpansionSeed
		var connectsJSON, constraintsJSON []byte
		if err := rows.Scan(&s.ID, &s.CampaignID, &s.Kind, &s.Trigger, &connectsJSON, &s.Tone, &constraintsJSON, &s.Used, &s.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(connectsJSON, &s.ConnectsTo)
		_ = json.Unmarshal(constraintsJSON, &s.Constraints)
		seeds = append(seeds, s)
	}
	return seeds, nil
}

func (r *ExpansionSeedRepo) ListUnused(ctx context.Context, campaignID string) ([]domain.ExpansionSeed, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, kind, trigger_text, connects_to, tone, constraints, used, created_at
		 FROM expansion_seeds WHERE campaign_id = $1 AND used = false ORDER BY created_at`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list unused seeds: %w", err)
	}
	defer rows.Close()

	var seeds []domain.ExpansionSeed
	for rows.Next() {
		var s domain.ExpansionSeed
		var connectsJSON, constraintsJSON []byte
		if err := rows.Scan(&s.ID, &s.CampaignID, &s.Kind, &s.Trigger, &connectsJSON, &s.Tone, &constraintsJSON, &s.Used, &s.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(connectsJSON, &s.ConnectsTo)
		_ = json.Unmarshal(constraintsJSON, &s.Constraints)
		seeds = append(seeds, s)
	}
	return seeds, nil
}

func (r *ExpansionSeedRepo) MarkUsed(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE expansion_seeds SET used = true WHERE id = $1`, id)
	return err
}
