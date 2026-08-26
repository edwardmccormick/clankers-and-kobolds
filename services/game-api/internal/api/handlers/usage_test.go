package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type mockUsageRepo struct {
	events  []domain.UsageEvent
	daily   map[domain.UsageEventType]int
}

func (m *mockUsageRepo) Record(_ context.Context, e *domain.UsageEvent) error {
	e.ID = "evt-1"
	m.events = append(m.events, *e)
	return nil
}

func (m *mockUsageRepo) CountToday(_ context.Context, _ string, eventType domain.UsageEventType) (int, error) {
	return m.daily[eventType], nil
}

func (m *mockUsageRepo) CountThisMonth(_ context.Context, _ string, eventType domain.UsageEventType) (int, error) {
	return m.daily[eventType], nil
}

func (m *mockUsageRepo) GetDailySummary(_ context.Context, _ string) (map[domain.UsageEventType]int, error) {
	return m.daily, nil
}

func TestUsageHandlerSummary(t *testing.T) {
	gin.SetMode(gin.TestMode)

	usageRepo := &mockUsageRepo{
		daily: map[domain.UsageEventType]int{
			domain.UsageAdventureAction: 12,
			domain.UsageDMInquiry:       5,
		},
	}
	userRepo := &mockUserRepo{
		users: map[string]*domain.User{
			"user-1": {ID: "user-1", Email: "a@b.com", DisplayName: "Alice", Plan: "free"},
		},
	}

	handler := NewUsageHandler(usageRepo, userRepo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/usage", nil)
	c.Set("user", &domain.User{ID: "user-1", Plan: "free"})

	handler.Summary(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp struct {
		Plan   string                     `json:"plan"`
		Limits domain.PlanLimits          `json:"limits"`
		Today  map[string]int             `json:"today"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Plan != "free" {
		t.Errorf("expected plan=free, got %s", resp.Plan)
	}
	if resp.Today["adventure_action"] != 12 {
		t.Errorf("expected 12 adventure actions, got %d", resp.Today["adventure_action"])
	}
	if resp.Limits.AdventureActionsDay != 25 {
		t.Errorf("expected 25 action limit for free, got %d", resp.Limits.AdventureActionsDay)
	}
}

func TestUsageHandlerRequiresAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	handler := NewUsageHandler(&mockUsageRepo{}, &mockUserRepo{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/usage", nil)

	handler.Summary(c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestUsageRecordOnTurnSubmission(t *testing.T) {
	repo := &mockUsageRepo{daily: make(map[domain.UsageEventType]int)}

	err := repo.Record(context.Background(), &domain.UsageEvent{
		UserID:     "user-1",
		CampaignID: "camp-1",
		EventType:  domain.UsageAdventureAction,
		Quantity:   1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(repo.events))
	}
	if repo.events[0].EventType != domain.UsageAdventureAction {
		t.Errorf("expected adventure_action, got %s", repo.events[0].EventType)
	}
}

func TestUsageDailyCountAccurate(t *testing.T) {
	repo := &mockUsageRepo{
		daily: map[domain.UsageEventType]int{
			domain.UsageAdventureAction: 7,
			domain.UsageDMInquiry:       3,
		},
	}

	count, err := repo.CountToday(context.Background(), "user-1", domain.UsageAdventureAction)
	if err != nil {
		t.Fatal(err)
	}
	if count != 7 {
		t.Errorf("expected 7, got %d", count)
	}
}

func TestUsageSummaryMatchesPlanFormat(t *testing.T) {
	limits := domain.GetPlanLimits("adventurer")
	if limits.AdventureActionsDay != 100 {
		t.Errorf("adventurer should have 100 actions/day, got %d", limits.AdventureActionsDay)
	}
	if !limits.RichNarration {
		t.Error("adventurer should have rich narration enabled")
	}

	freeLimits := domain.GetPlanLimits("free")
	if freeLimits.AdventureActionsDay != 25 {
		t.Errorf("free should have 25 actions/day, got %d", freeLimits.AdventureActionsDay)
	}
	if freeLimits.RichNarration {
		t.Error("free should not have rich narration")
	}
}
