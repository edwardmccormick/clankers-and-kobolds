package llm

import (
	"context"
	"fmt"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type mockRecorder struct {
	events []*domain.ModelCostEvent
}

func (m *mockRecorder) Record(_ context.Context, e *domain.ModelCostEvent) error {
	m.events = append(m.events, e)
	return nil
}

func TestLoggingRouterRecordsSuccessEvent(t *testing.T) {
	inner := &stubProvider{name: "google", resp: &CompletionResponse{Content: "ok", Model: "gemini-flash", InputTokens: 100, OutputTokens: 50}}
	base := NewDefaultRouter(inner)
	rec := &mockRecorder{}
	router := NewLoggingRouter(base, rec)

	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase: UseNarration,
		Prompt:  "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "ok" {
		t.Errorf("expected text 'ok', got %q", resp.Text)
	}
	if len(rec.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(rec.events))
	}
	evt := rec.events[0]
	if evt.UseCase != "narration" {
		t.Errorf("use case = %q, want narration", evt.UseCase)
	}
	if !evt.Success {
		t.Error("expected success=true")
	}
	if evt.InputTokens != 100 || evt.OutputTokens != 50 {
		t.Errorf("tokens = %d/%d, want 100/50", evt.InputTokens, evt.OutputTokens)
	}
	if evt.CostUSD <= 0 {
		t.Error("expected positive cost estimate")
	}
	if evt.LatencyMS < 0 {
		t.Error("expected non-negative latency")
	}
}

func TestLoggingRouterRecordsFailureEvent(t *testing.T) {
	inner := &stubProvider{name: "broken", err: fmt.Errorf("rate limited")}
	base := NewDefaultRouter(inner)
	rec := &mockRecorder{}
	router := NewLoggingRouter(base, rec)

	_, err := router.Complete(context.Background(), ModelRequest{UseCase: UseIntent, Prompt: "test"})
	if err == nil {
		t.Fatal("expected error")
	}
	if len(rec.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(rec.events))
	}
	evt := rec.events[0]
	if evt.Success {
		t.Error("expected success=false")
	}
	if evt.ErrorType == "" {
		t.Error("expected error type to be set")
	}
}

func TestLoggingRouterMultiCallAggregation(t *testing.T) {
	inner := &stubProvider{name: "google", resp: &CompletionResponse{Content: "ok", Model: "gemini-flash", InputTokens: 100, OutputTokens: 50}}
	base := NewDefaultRouter(inner)
	rec := &mockRecorder{}
	router := NewLoggingRouter(base, rec)

	useCases := []ModelUseCase{UseIntent, UseNarration, UseAdjudication, UseIntent, UseNarration}
	for _, uc := range useCases {
		_, err := router.Complete(context.Background(), ModelRequest{UseCase: uc, Prompt: "test"})
		if err != nil {
			t.Fatal(err)
		}
	}

	if len(rec.events) != 5 {
		t.Fatalf("expected 5 events, got %d", len(rec.events))
	}

	byUseCase := map[string]int{}
	for _, evt := range rec.events {
		byUseCase[evt.UseCase]++
	}
	if byUseCase["intent"] != 2 {
		t.Errorf("intent calls = %d, want 2", byUseCase["intent"])
	}
	if byUseCase["narration"] != 2 {
		t.Errorf("narration calls = %d, want 2", byUseCase["narration"])
	}
	if byUseCase["adjudication"] != 1 {
		t.Errorf("adjudication calls = %d, want 1", byUseCase["adjudication"])
	}
}

func TestLoggingRouterPreservesResponseFields(t *testing.T) {
	inner := &stubProvider{name: "google", resp: &CompletionResponse{
		Content:      "the orc charges",
		Model:        "gemini-flash",
		InputTokens:  200,
		OutputTokens: 100,
	}}
	base := NewDefaultRouter(inner)
	rec := &mockRecorder{}
	router := NewLoggingRouter(base, rec)

	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase: UseNarration,
		Prompt:  "test",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "the orc charges" {
		t.Errorf("text = %q, want 'the orc charges'", resp.Text)
	}
	if resp.Provider != "google" {
		t.Errorf("provider = %q, want google", resp.Provider)
	}
	if resp.Model != "gemini-flash" {
		t.Errorf("model = %q, want gemini-flash", resp.Model)
	}
	if resp.InputTokens != 200 || resp.OutputTokens != 100 {
		t.Errorf("tokens = %d/%d, want 200/100", resp.InputTokens, resp.OutputTokens)
	}
	if resp.UseCase != UseNarration {
		t.Errorf("use case = %q, want narration", resp.UseCase)
	}
}

func TestLoggingRouterEstimatesCost(t *testing.T) {
	inner := &stubProvider{name: "p", resp: &CompletionResponse{Content: "ok", Model: "gpt-4o-mini", InputTokens: 1000, OutputTokens: 500}}
	base := NewDefaultRouter(inner)
	rec := &mockRecorder{}
	router := NewLoggingRouter(base, rec)

	resp, _ := router.Complete(context.Background(), ModelRequest{UseCase: UseNarration, Prompt: "test"})

	// gpt-4o-mini: $0.15/1M in, $0.60/1M out
	// 1000 in = $0.00015, 500 out = $0.0003 → total ~$0.00045
	if resp.CostUSD < 0.0004 || resp.CostUSD > 0.0005 {
		t.Errorf("cost = %f, expected ~0.00045", resp.CostUSD)
	}
}
