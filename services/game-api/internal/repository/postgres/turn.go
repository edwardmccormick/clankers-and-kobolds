package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type TurnRepo struct {
	db db.DBTX
}

func NewTurnRepo(pool *pgxpool.Pool) *TurnRepo {
	return &TurnRepo{db: pool}
}

func (r *TurnRepo) Create(ctx context.Context, req domain.SubmitTurnRequest) (*domain.Turn, error) {
	t := &domain.Turn{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO turns (campaign_id, character_id, scene_id, say, do_action)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, campaign_id, character_id, scene_id, say, do_action, created_at`,
		req.CampaignID, req.CharacterID, req.SceneID, req.Say, req.Do,
	).Scan(&t.ID, &t.CampaignID, &t.CharacterID, &t.SceneID, &t.Say, &t.Do, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TurnRepo) Get(ctx context.Context, id string) (*domain.Turn, error) {
	t := &domain.Turn{}
	err := r.db.QueryRow(ctx,
		`SELECT id, campaign_id, character_id, scene_id, say, do_action, created_at
		 FROM turns WHERE id = $1`, id,
	).Scan(&t.ID, &t.CampaignID, &t.CharacterID, &t.SceneID, &t.Say, &t.Do, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}
