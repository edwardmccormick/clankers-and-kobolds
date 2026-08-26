package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type CostEventRepo struct {
	db db.DBTX
}

func NewCostEventRepo(pool *pgxpool.Pool) *CostEventRepo {
	return &CostEventRepo{db: pool}
}

func (r *CostEventRepo) Record(ctx context.Context, e *domain.ModelCostEvent) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO model_cost_events (user_id, campaign_id, turn_id, use_case, provider, model, input_tokens, output_tokens, cost_usd, latency_ms, success, error_type)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 RETURNING id, created_at`,
		nilIfEmpty(e.UserID), nilIfEmpty(e.CampaignID), nilIfEmpty(e.TurnID),
		e.UseCase, e.Provider, e.Model,
		e.InputTokens, e.OutputTokens, e.CostUSD, e.LatencyMS,
		e.Success, nilIfEmpty(e.ErrorType),
	).Scan(&e.ID, &e.CreatedAt)
}

func (r *CostEventRepo) ListByCampaign(ctx context.Context, campaignID string, limit int) ([]domain.ModelCostEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, campaign_id, turn_id, use_case, provider, model,
		        input_tokens, output_tokens, cost_usd, latency_ms, success, error_type, created_at
		 FROM model_cost_events
		 WHERE campaign_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2`, campaignID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.ModelCostEvent
	for rows.Next() {
		var e domain.ModelCostEvent
		var userID, campaignID, turnID, errorType *string
		if err := rows.Scan(&e.ID, &userID, &campaignID, &turnID,
			&e.UseCase, &e.Provider, &e.Model,
			&e.InputTokens, &e.OutputTokens, &e.CostUSD, &e.LatencyMS,
			&e.Success, &errorType, &e.CreatedAt); err != nil {
			return nil, err
		}
		if userID != nil {
			e.UserID = *userID
		}
		if campaignID != nil {
			e.CampaignID = *campaignID
		}
		if turnID != nil {
			e.TurnID = *turnID
		}
		if errorType != nil {
			e.ErrorType = *errorType
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *CostEventRepo) SumByCampaign(ctx context.Context, campaignID string) (*domain.CostSummary, error) {
	var s domain.CostSummary
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(cost_usd), 0), COALESCE(SUM(input_tokens), 0),
		        COALESCE(SUM(output_tokens), 0), COUNT(*)
		 FROM model_cost_events
		 WHERE campaign_id = $1`, campaignID,
	).Scan(&s.TotalCostUSD, &s.TotalInputTokens, &s.TotalOutputTokens, &s.CallCount)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *CostEventRepo) SumByUseCase(ctx context.Context, campaignID string) (map[string]*domain.CostSummary, error) {
	rows, err := r.db.Query(ctx,
		`SELECT use_case, COALESCE(SUM(cost_usd), 0), COALESCE(SUM(input_tokens), 0),
		        COALESCE(SUM(output_tokens), 0), COUNT(*)
		 FROM model_cost_events
		 WHERE campaign_id = $1
		 GROUP BY use_case`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]*domain.CostSummary)
	for rows.Next() {
		var useCase string
		var s domain.CostSummary
		if err := rows.Scan(&useCase, &s.TotalCostUSD, &s.TotalInputTokens, &s.TotalOutputTokens, &s.CallCount); err != nil {
			return nil, err
		}
		result[useCase] = &s
	}
	return result, rows.Err()
}

