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

type mockCostEventRepo struct {
	events    []domain.ModelCostEvent
	summary   *domain.CostSummary
	byUseCase map[string]*domain.CostSummary
}

func (m *mockCostEventRepo) Record(_ context.Context, e *domain.ModelCostEvent) error {
	m.events = append(m.events, *e)
	return nil
}

func (m *mockCostEventRepo) ListByCampaign(_ context.Context, _ string, _ int) ([]domain.ModelCostEvent, error) {
	return m.events, nil
}

func (m *mockCostEventRepo) SumByCampaign(_ context.Context, _ string) (*domain.CostSummary, error) {
	return m.summary, nil
}

func (m *mockCostEventRepo) SumByUseCase(_ context.Context, _ string) (map[string]*domain.CostSummary, error) {
	return m.byUseCase, nil
}

func TestCostHandlerSummary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockCostEventRepo{
		summary: &domain.CostSummary{
			TotalCostUSD:      0.00123,
			TotalInputTokens:  5000,
			TotalOutputTokens: 2500,
			CallCount:         10,
		},
		byUseCase: map[string]*domain.CostSummary{
			"narration": {TotalCostUSD: 0.0008, CallCount: 4},
			"intent":    {TotalCostUSD: 0.0004, CallCount: 6},
		},
	}

	h := NewCostHandler(repo)
	r := gin.New()
	r.GET("/api/campaigns/:campaignId/costs", h.Summary)

	req := httptest.NewRequest(http.MethodGet, "/api/campaigns/camp1/costs", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var body struct {
		Total     domain.CostSummary            `json:"total"`
		ByUseCase map[string]*domain.CostSummary `json:"byUseCase"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Total.CallCount != 10 {
		t.Errorf("total call count = %d, want 10", body.Total.CallCount)
	}
	if len(body.ByUseCase) != 2 {
		t.Errorf("by use case count = %d, want 2", len(body.ByUseCase))
	}
	if body.ByUseCase["narration"].CallCount != 4 {
		t.Errorf("narration calls = %d, want 4", body.ByUseCase["narration"].CallCount)
	}
}

func TestCostHandlerEvents(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &mockCostEventRepo{
		events: []domain.ModelCostEvent{
			{ID: "e1", UseCase: "narration", Provider: "google", Model: "gemini-flash", Success: true, CostUSD: 0.001},
			{ID: "e2", UseCase: "intent", Provider: "google", Model: "gemini-flash", Success: true, CostUSD: 0.0005},
		},
	}

	h := NewCostHandler(repo)
	r := gin.New()
	r.GET("/api/campaigns/:campaignId/costs/events", h.Events)

	req := httptest.NewRequest(http.MethodGet, "/api/campaigns/camp1/costs/events?limit=10", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var events []domain.ModelCostEvent
	if err := json.Unmarshal(w.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Errorf("event count = %d, want 2", len(events))
	}
}
