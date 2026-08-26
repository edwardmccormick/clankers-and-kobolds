package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type InterestSignalRepo struct {
	db db.DBTX
}

func NewInterestSignalRepo(pool *pgxpool.Pool) *InterestSignalRepo {
	return &InterestSignalRepo{db: pool}
}

func (r *InterestSignalRepo) Record(ctx context.Context, s *domain.InterestSignal) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO interest_signals (campaign_id, target_type, target_id, strength, reason)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`,
		s.CampaignID, s.TargetType, s.TargetID, s.Strength, s.Reason,
	).Scan(&s.ID, new(interface{}))
}

func (r *InterestSignalRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.InterestSignal, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, target_type, target_id, strength, reason
		 FROM interest_signals WHERE campaign_id = $1 ORDER BY created_at DESC`, campaignID)
	if err != nil {
		return nil, fmt.Errorf("list interest signals: %w", err)
	}
	defer rows.Close()

	var signals []domain.InterestSignal
	for rows.Next() {
		var s domain.InterestSignal
		if err := rows.Scan(&s.ID, &s.CampaignID, &s.TargetType, &s.TargetID, &s.Strength, &s.Reason); err != nil {
			return nil, err
		}
		signals = append(signals, s)
	}
	return signals, nil
}

func (r *InterestSignalRepo) TopTargets(ctx context.Context, campaignID string, limit int) ([]domain.InterestSignal, error) {
	rows, err := r.db.Query(ctx,
		`SELECT target_type, target_id, SUM(strength) as total_strength
		 FROM interest_signals WHERE campaign_id = $1
		 GROUP BY target_type, target_id ORDER BY total_strength DESC LIMIT $2`, campaignID, limit)
	if err != nil {
		return nil, fmt.Errorf("top targets: %w", err)
	}
	defer rows.Close()

	var signals []domain.InterestSignal
	for rows.Next() {
		var s domain.InterestSignal
		s.CampaignID = campaignID
		if err := rows.Scan(&s.TargetType, &s.TargetID, &s.Strength); err != nil {
			return nil, err
		}
		signals = append(signals, s)
	}
	return signals, nil
}
