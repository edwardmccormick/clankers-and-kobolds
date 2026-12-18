package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type MessageRepo struct {
	db db.DBTX
}

func NewMessageRepo(pool *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{db: pool}
}

func (r *MessageRepo) Create(ctx context.Context, m *domain.GameMessage) error {
	return r.db.QueryRow(ctx,
		`INSERT INTO messages (turn_id, speaker, speaker_name, entity_id, content, visibility)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		m.TurnID, m.Speaker, m.SpeakerName, m.EntityID, m.Content, m.Visibility,
	).Scan(&m.ID, &m.CreatedAt)
}

func (r *MessageRepo) CreateMany(ctx context.Context, msgs []domain.GameMessage) error {
	for i := range msgs {
		if err := r.Create(ctx, &msgs[i]); err != nil {
			return err
		}
	}
	return nil
}

// ListByCampaign returns the current run's messages (since the last restart).
func (r *MessageRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.GameMessage, error) {
	rows, err := r.db.Query(ctx,
		`SELECT m.id, m.turn_id, m.speaker, m.speaker_name, m.entity_id, m.content, m.visibility, m.created_at
		 FROM messages m
		 JOIN turns t ON t.id = m.turn_id
		 JOIN campaigns c ON c.id = t.campaign_id
		 WHERE t.campaign_id = $1 AND (c.restarted_at IS NULL OR t.created_at > c.restarted_at)
		 ORDER BY m.created_at ASC`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []domain.GameMessage
	for rows.Next() {
		var m domain.GameMessage
		if err := rows.Scan(&m.ID, &m.TurnID, &m.Speaker, &m.SpeakerName, &m.EntityID, &m.Content, &m.Visibility, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}
