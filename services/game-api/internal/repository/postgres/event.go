package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/db"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type EventRepo struct {
	db db.DBTX
}

func NewEventRepo(pool *pgxpool.Pool) *EventRepo {
	return &EventRepo{db: pool}
}

func (r *EventRepo) Append(ctx context.Context, turnID string, eventType domain.GameEventType, payload any) error {
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx,
		`INSERT INTO game_events (turn_id, type, payload) VALUES ($1, $2, $3)`,
		turnID, eventType, payloadJSON,
	)
	return err
}

func (r *EventRepo) AppendMany(ctx context.Context, turnID string, events []domain.StateEvent) error {
	for _, e := range events {
		payloadJSON, _ := json.Marshal(e)
		_, err := r.db.Exec(ctx,
			`INSERT INTO state_events (turn_id, type, entity_id, object_id, before_val, after_val)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			turnID, e.Type, nilIfEmpty(e.EntityID), nilIfEmpty(e.ObjectID),
			jsonOrNull(e.Before), jsonOrNull(e.After),
		)
		if err != nil {
			return err
		}
		_, _ = r.db.Exec(ctx,
			`INSERT INTO game_events (turn_id, type, payload) VALUES ($1, $2, $3)`,
			turnID, domain.GameEventType(e.Type), payloadJSON,
		)
	}
	return nil
}

// ListByCampaign returns the current run's events (since the last restart).
func (r *EventRepo) ListByCampaign(ctx context.Context, campaignID string) ([]domain.GameEvent, error) {
	rows, err := r.db.Query(ctx,
		`SELECT e.id, e.turn_id, e.type, e.payload, e.created_at
		 FROM game_events e
		 JOIN turns t ON t.id = e.turn_id
		 JOIN campaigns c ON c.id = t.campaign_id
		 WHERE t.campaign_id = $1 AND (c.restarted_at IS NULL OR t.created_at > c.restarted_at)
		 ORDER BY e.created_at ASC`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.GameEvent
	for rows.Next() {
		var ev domain.GameEvent
		if err := rows.Scan(&ev.ID, &ev.TurnID, &ev.Type, &ev.Payload, &ev.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func jsonOrNull(m map[string]any) []byte {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	return b
}
