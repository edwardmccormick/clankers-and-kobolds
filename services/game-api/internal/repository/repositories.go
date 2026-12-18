package repository

import (
	"context"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type CampaignRepo interface {
	Create(ctx context.Context, c *domain.Campaign) error
	Get(ctx context.Context, id string) (*domain.Campaign, error)
	List(ctx context.Context) ([]domain.Campaign, error)
	// Restart puts the world and every character back to how they started.
	Restart(ctx context.Context, id string) error
}

type CharacterRepo interface {
	Create(ctx context.Context, c *domain.PlayerCharacter) error
	Get(ctx context.Context, id string) (*domain.PlayerCharacter, error)
	Update(ctx context.Context, c *domain.PlayerCharacter) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.PlayerCharacter, error)
}

type SceneRepo interface {
	Create(ctx context.Context, s *domain.Scene) error
	Get(ctx context.Context, id string) (*domain.Scene, error)
	Update(ctx context.Context, s *domain.Scene) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.Scene, error)
	CreateZone(ctx context.Context, z *domain.SceneZone) error
	CreateObject(ctx context.Context, o *domain.SceneObject) error
}

type EntityRepo interface {
	Create(ctx context.Context, e *domain.Entity) error
	Get(ctx context.Context, id string) (*domain.Entity, error)
	ListByScene(ctx context.Context, sceneID string) ([]domain.Entity, error)
	Update(ctx context.Context, e *domain.Entity) error
}

type TurnRepo interface {
	Create(ctx context.Context, req domain.SubmitTurnRequest) (*domain.Turn, error)
	Get(ctx context.Context, id string) (*domain.Turn, error)
}

type MessageRepo interface {
	Create(ctx context.Context, m *domain.GameMessage) error
	CreateMany(ctx context.Context, msgs []domain.GameMessage) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.GameMessage, error)
}

type EventRepo interface {
	Append(ctx context.Context, turnID string, eventType domain.GameEventType, payload any) error
	AppendMany(ctx context.Context, turnID string, events []domain.StateEvent) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.GameEvent, error)
}

type MemoryRepo interface {
	Create(ctx context.Context, m *domain.MemoryEntry) error
	CreateMany(ctx context.Context, entries []domain.MemoryEntry) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.MemoryEntry, error)
	ListByType(ctx context.Context, campaignID string, memType string) ([]domain.MemoryEntry, error)
}

type ContractRepo interface {
	Create(ctx context.Context, c *domain.DMContract) error
	ListActive(ctx context.Context, campaignID, sceneID string) ([]domain.DMContract, error)
	Expire(ctx context.Context, id string) error
	ExpireByScene(ctx context.Context, campaignID, sceneID string) error
}

type ExpansionSeedRepo interface {
	Create(ctx context.Context, s *domain.ExpansionSeed) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.ExpansionSeed, error)
	ListUnused(ctx context.Context, campaignID string) ([]domain.ExpansionSeed, error)
	MarkUsed(ctx context.Context, id string) error
}

type ClueRepo interface {
	Create(ctx context.Context, c *domain.Clue) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.Clue, error)
	ListByScene(ctx context.Context, sceneID string) ([]domain.Clue, error)
	ListUndiscovered(ctx context.Context, campaignID string) ([]domain.Clue, error)
	MarkDiscovered(ctx context.Context, id string) error
}

type InterestSignalRepo interface {
	Record(ctx context.Context, s *domain.InterestSignal) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.InterestSignal, error)
	TopTargets(ctx context.Context, campaignID string, limit int) ([]domain.InterestSignal, error)
}

type PrepCardRepo interface {
	Create(ctx context.Context, c *domain.PrepCard) error
	ListByCampaign(ctx context.Context, campaignID string) ([]domain.PrepCard, error)
}

type UserRepo interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdatePlan(ctx context.Context, id, plan string) error
}

type SessionRepo interface {
	Create(ctx context.Context, s *domain.Session) error
	GetByToken(ctx context.Context, token string) (*domain.Session, error)
	Delete(ctx context.Context, id string) error
	DeleteExpired(ctx context.Context) error
}

type UsageRepo interface {
	Record(ctx context.Context, e *domain.UsageEvent) error
	CountToday(ctx context.Context, userID string, eventType domain.UsageEventType) (int, error)
	CountThisMonth(ctx context.Context, userID string, eventType domain.UsageEventType) (int, error)
	GetDailySummary(ctx context.Context, userID string) (map[domain.UsageEventType]int, error)
}

type CostEventRepo interface {
	Record(ctx context.Context, e *domain.ModelCostEvent) error
	ListByCampaign(ctx context.Context, campaignID string, limit int) ([]domain.ModelCostEvent, error)
	SumByCampaign(ctx context.Context, campaignID string) (*domain.CostSummary, error)
	SumByUseCase(ctx context.Context, campaignID string) (map[string]*domain.CostSummary, error)
}
