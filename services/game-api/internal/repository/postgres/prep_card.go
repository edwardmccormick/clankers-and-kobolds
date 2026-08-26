package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type PrepCardRepo struct {
	db db.DBTX
}

func NewPrepCardRepo(pool *pgxpool.Pool) *PrepCardRepo {
	return &PrepCardRepo{db: pool}
}

func (r *PrepCardRepo) Create(ctx context.Context, c *domain.PrepCard) error {
	connectsJSON, _ := json.Marshal(c.ConnectsTo)
	return r.db.QueryRow(ctx,
		`INSERT INTO prep_cards (campaign_id, title, use_when, summary, connects_to)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		c.CampaignID, c.Title, c.UseWhen, c.Summary, connectsJSON,
	).Scan(&c.ID)
}

func (r *PrepCardRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.PrepCard, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, title, use_when, summary, connects_to
		 FROM prep_cards WHERE campaign_id = $1 ORDER BY created_at DESC`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list prep cards: %w", err)
	}
	defer rows.Close()

	var cards []domain.PrepCard
	for rows.Next() {
		var c domain.PrepCard
		var connectsJSON []byte
		if err := rows.Scan(&c.ID, &c.CampaignID, &c.Title, &c.UseWhen, &c.Summary, &connectsJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(connectsJSON, &c.ConnectsTo)
		cards = append(cards, c)
	}
	return cards, nil
}
