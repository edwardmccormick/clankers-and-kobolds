package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type MemoryRepo struct {
	db db.DBTX
}

func NewMemoryRepo(pool *pgxpool.Pool) *MemoryRepo {
	return &MemoryRepo{db: pool}
}

// currentRun limits memories to the campaign's current run. A memory belongs to
// its turn's run, even if it was saved after a restart.
const currentRun = `NOT EXISTS (SELECT 1 FROM campaigns c WHERE c.id = m.campaign_id
	AND COALESCE((SELECT t.created_at FROM turns t WHERE t.id = m.turn_id), m.created_at) <= c.restarted_at)`

func (r *MemoryRepo) Create(ctx context.Context, m *domain.MemoryEntry) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO memory_entries (campaign_id, turn_id, type, content) VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		m.CampaignID, m.TurnID, m.Type, m.Content,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *MemoryRepo) CreateMany(ctx context.Context, entries []domain.MemoryEntry) error {
	for i := range entries {
		if err := r.Create(ctx, &entries[i]); err != nil {
			return err
		}
	}
	return nil
}

func (r *MemoryRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.MemoryEntry, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, turn_id, type, content, created_at FROM memory_entries m WHERE campaign_id = $1 AND `+currentRun+` ORDER BY created_at ASC`,
		campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.MemoryEntry
	for rows.Next() {
		var e domain.MemoryEntry
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.TurnID, &e.Type, &e.Content, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (r *MemoryRepo) ListByType(ctx context.Context, campaignID string, memType string) ([]domain.MemoryEntry, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, campaign_id, turn_id, type, content, created_at FROM memory_entries m WHERE campaign_id = $1 AND type = $2 AND `+currentRun+` ORDER BY created_at ASC`,
		campaignID, memType,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.MemoryEntry
	for rows.Next() {
		var e domain.MemoryEntry
		if err := rows.Scan(&e.ID, &e.CampaignID, &e.TurnID, &e.Type, &e.Content, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
