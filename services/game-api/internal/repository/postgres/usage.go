package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type UsageRepo struct {
	db db.DBTX
}

func NewUsageRepo(pool *pgxpool.Pool) *UsageRepo {
	return &UsageRepo{db: pool}
}

func (r *UsageRepo) Record(ctx context.Context, e *domain.UsageEvent) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO usage_events (user_id, campaign_id, event_type, quantity, cost_class, cost_usd)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		e.UserID, nilIfEmpty(e.CampaignID), string(e.EventType), e.Quantity, e.CostClass, e.CostUSD,
	).Scan(&e.ID, &e.CreatedAt)
}

func (r *UsageRepo) CountToday(ctx context.Context, userID string, eventType domain.UsageEventType) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(quantity), 0) FROM usage_events
		 WHERE user_id = $1 AND event_type = $2
		 AND created_at >= date_trunc('day', now())`,
		userID, string(eventType),
	).Scan(&count)
	return count, err
}

func (r *UsageRepo) CountThisMonth(ctx context.Context, userID string, eventType domain.UsageEventType) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(quantity), 0) FROM usage_events
		 WHERE user_id = $1 AND event_type = $2
		 AND created_at >= date_trunc('month', now())`,
		userID, string(eventType),
	).Scan(&count)
	return count, err
}

func (r *UsageRepo) GetDailySummary(ctx context.Context, userID string) (map[domain.UsageEventType]int, error) {
	rows, err := r.db.Query(ctx,
		`SELECT event_type, COALESCE(SUM(quantity), 0)
		 FROM usage_events
		 WHERE user_id = $1 AND created_at >= date_trunc('day', now())
		 GROUP BY event_type`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[domain.UsageEventType]int)
	for rows.Next() {
		var eventType string
		var count int
		if err := rows.Scan(&eventType, &count); err != nil {
			return nil, err
		}
		result[domain.UsageEventType(eventType)] = count
	}
	return result, rows.Err()
}

