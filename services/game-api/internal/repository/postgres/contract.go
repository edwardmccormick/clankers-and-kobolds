package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ContractRepo struct {
	db db.DBTX
}

func NewContractRepo(pool *pgxpool.Pool) *ContractRepo {
	return &ContractRepo{db: pool}
}

func (r *ContractRepo) Create(ctx context.Context, c *domain.DMContract) error {
	checksJSON, _ := json.Marshal(c.ProposedChecks)
	constraintsJSON, _ := json.Marshal(c.Constraints)
	caveatsJSON, _ := json.Marshal(c.Caveats)

	return r.db.QueryRow(ctx,
		`INSERT INTO dm_contracts (campaign_id, scene_id, scope, expires_on, player_prompt, dm_response, proposed_checks, constraints, caveats)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id, created_at`,
		c.CampaignID, c.SceneID, c.Scope, c.ExpiresOn, c.PlayerPrompt, c.DMResponse,
		checksJSON, constraintsJSON, caveatsJSON,
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *ContractRepo) ListActive(ctx context.Context, campaignID, sceneID string) ([]domain.DMContract, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, scene_id, scope, expires_on, player_prompt, dm_response,
		        proposed_checks, constraints, caveats, active, created_at
		 FROM dm_contracts
		 WHERE campaign_id = $1 AND scene_id = $2 AND active = TRUE
		 ORDER BY created_at DESC`, campaignID, sceneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contracts []domain.DMContract
	for rows.Next() {
		var c domain.DMContract
		var checksJSON, constraintsJSON, caveatsJSON []byte
		if err := rows.Scan(&c.ID, &c.CampaignID, &c.SceneID, &c.Scope, &c.ExpiresOn,
			&c.PlayerPrompt, &c.DMResponse, &checksJSON, &constraintsJSON, &caveatsJSON,
			&c.Active, &c.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(checksJSON, &c.ProposedChecks)
		_ = json.Unmarshal(constraintsJSON, &c.Constraints)
		_ = json.Unmarshal(caveatsJSON, &c.Caveats)
		contracts = append(contracts, c)
	}
	return contracts, rows.Err()
}

func (r *ContractRepo) Expire(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `UPDATE dm_contracts SET active = FALSE WHERE id = $1`, id)
	return err
}

func (r *ContractRepo) ExpireByScene(ctx context.Context, campaignID, sceneID string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE dm_contracts SET active = FALSE
		 WHERE campaign_id = $1 AND scene_id = $2 AND active = TRUE AND expires_on = 'scene_change'`,
		campaignID, sceneID)
	return err
}
