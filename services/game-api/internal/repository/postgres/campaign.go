package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type CampaignRepo struct {
	db db.DBTX
}

func NewCampaignRepo(pool *pgxpool.Pool) *CampaignRepo {
	return &CampaignRepo{db: pool}
}

func NewCampaignRepoFromTx(tx db.DBTX) *CampaignRepo {
	return &CampaignRepo{db: tx}
}

func (r *CampaignRepo) Create(ctx context.Context, c *domain.Campaign) error {
	toneJSON, _ := json.Marshal(c.Tone)
	configJSON, _ := json.Marshal(c.TableConfig)
	return r.db.QueryRow(ctx,
		`INSERT INTO campaigns (title, preamble, genre, ruleset, strictness, tone, table_config, user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id, created_at`,
		c.Title, c.Preamble, c.Genre, c.Ruleset, c.Strictness, toneJSON, configJSON, nilIfEmpty(c.UserID),
	).Scan(&c.ID, &c.CreatedAt)
}

func (r *CampaignRepo) List(ctx context.Context) ([]domain.Campaign, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, title, preamble, genre, ruleset, strictness, tone, table_config, created_at
		 FROM campaigns ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []domain.Campaign
	for rows.Next() {
		c := domain.Campaign{}
		var toneJSON, configJSON []byte
		var userID *string
		if err := rows.Scan(&c.ID, &userID, &c.Title, &c.Preamble, &c.Genre, &c.Ruleset, &c.Strictness, &toneJSON, &configJSON, &c.CreatedAt); err != nil {
			return nil, err
		}
		if userID != nil {
			c.UserID = *userID
		}
		json.Unmarshal(toneJSON, &c.Tone)
		json.Unmarshal(configJSON, &c.TableConfig)
		campaigns = append(campaigns, c)
	}
	return campaigns, rows.Err()
}

func (r *CampaignRepo) Get(ctx context.Context, id string) (*domain.Campaign, error) {
	c := &domain.Campaign{}
	var toneJSON, configJSON []byte
	var userID *string
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, title, preamble, genre, ruleset, strictness, tone, table_config, created_at
		 FROM campaigns WHERE id = $1`, id,
	).Scan(&c.ID, &userID, &c.Title, &c.Preamble, &c.Genre, &c.Ruleset, &c.Strictness, &toneJSON, &configJSON, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	if userID != nil {
		c.UserID = *userID
	}
	json.Unmarshal(toneJSON, &c.Tone)
	json.Unmarshal(configJSON, &c.TableConfig)
	return c, nil
}
