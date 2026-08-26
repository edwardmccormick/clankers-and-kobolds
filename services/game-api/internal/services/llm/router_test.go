package llm

import (
	"context"
	"fmt"
	"testing"
)

type stubProvider struct {
	name    string
	err     error
	resp    *CompletionResponse
	lastReq CompletionRequest
}

func (s *stubProvider) Name() string { return s.name }
func (s *stubProvider) Complete(_ context.Context, req CompletionRequest) (*CompletionResponse, error) {
	s.lastReq = req
	if s.err != nil {
		return nil, s.err
	}
	return s.resp, nil
}

func TestRouterSelectsPrimaryForUseCase(t *testing.T) {
	google := &stubProvider{name: "google", resp: &CompletionResponse{Content: "from google", Model: "gemini-flash", InputTokens: 10, OutputTokens: 5}}
	anthropic := &stubProvider{name: "anthropic", resp: &CompletionResponse{Content: "from anthropic", Model: "haiku", InputTokens: 20, OutputTokens: 10}}

	providers := map[string]Provider{"google": google, "anthropic": anthropic}
	routes := map[ModelUseCase]RouteConfig{
		UseNarration:    {Primary: "google:gemini-flash"},
		UseAdjudication: {Primary: "anthropic:haiku"},
	}

	router := NewModelRouter(providers, routes, nil)

	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase: UseNarration,
		System:  "sys",
		Prompt:  "narrate this",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "google" {
		t.Errorf("expected provider google, got %s", resp.Provider)
	}
	if google.lastReq.Model != "gemini-flash" {
		t.Errorf("expected model gemini-flash, got %s", google.lastReq.Model)
	}

	resp, err = router.Complete(context.Background(), ModelRequest{
		UseCase: UseAdjudication,
		System:  "sys",
		Prompt:  "adjudicate this",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "anthropic" {
		t.Errorf("expected provider anthropic, got %s", resp.Provider)
	}
}

func TestRouterFallsBackOnError(t *testing.T) {
	google := &stubProvider{name: "google", err: fmt.Errorf("rate limited")}
	anthropic := &stubProvider{name: "anthropic", resp: &CompletionResponse{Content: "fallback", Model: "haiku"}}

	providers := map[string]Provider{"google": google, "anthropic": anthropic}
	routes := map[ModelUseCase]RouteConfig{
		UseNarration: {Primary: "google:gemini-flash", Fallback: "anthropic:haiku"},
	}

	router := NewModelRouter(providers, routes, nil)
	resp, err := router.Complete(context.Background(), ModelRequest{UseCase: UseNarration, Prompt: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "anthropic" {
		t.Errorf("expected fallback to anthropic, got %s", resp.Provider)
	}
}

func TestRouterUsesGlobalFallbackForUnknownUseCase(t *testing.T) {
	fallback := &stubProvider{name: "fallback", resp: &CompletionResponse{Content: "ok", Model: "default"}}

	router := NewModelRouter(nil, nil, fallback)
	resp, err := router.Complete(context.Background(), ModelRequest{UseCase: UseEmbedding, Prompt: "embed this"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "fallback" {
		t.Errorf("expected fallback provider, got %s", resp.Provider)
	}
}

func TestRouterErrorsWhenNoProviderAvailable(t *testing.T) {
	router := NewModelRouter(nil, nil, nil)
	_, err := router.Complete(context.Background(), ModelRequest{UseCase: UseNarration, Prompt: "test"})
	if err == nil {
		t.Fatal("expected error when no providers available")
	}
}

func TestDefaultRouterRoutesEverythingToProvider(t *testing.T) {
	provider := &stubProvider{name: "default", resp: &CompletionResponse{Content: "ok", Model: "gpt-4o-mini"}}
	router := NewDefaultRouter(provider)

	for _, uc := range AllUseCases() {
		resp, err := router.Complete(context.Background(), ModelRequest{UseCase: uc, Prompt: "test"})
		if err != nil {
			t.Fatalf("use case %s: %v", uc, err)
		}
		if resp.Provider != "default" {
			t.Errorf("use case %s: expected default provider, got %s", uc, resp.Provider)
		}
	}
}

func TestRouterSetsUseCaseOnResponse(t *testing.T) {
	provider := &stubProvider{name: "p", resp: &CompletionResponse{Content: "ok", Model: "m"}}
	router := NewDefaultRouter(provider)

	resp, err := router.Complete(context.Background(), ModelRequest{UseCase: UseIntent, Prompt: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.UseCase != UseIntent {
		t.Errorf("expected UseCase %s, got %s", UseIntent, resp.UseCase)
	}
}

func TestRouterPassesThroughRequestFields(t *testing.T) {
	provider := &stubProvider{name: "p", resp: &CompletionResponse{Content: "ok", Model: "m"}}
	router := NewDefaultRouter(provider)

	_, err := router.Complete(context.Background(), ModelRequest{
		UseCase:     UseNarration,
		System:      "be dramatic",
		Prompt:      "the orc charges",
		Temperature: 0.7,
		MaxTokens:   2048,
		JSONSchema:  true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if provider.lastReq.SystemPrompt != "be dramatic" {
		t.Errorf("system prompt not passed through")
	}
	if provider.lastReq.UserPrompt != "the orc charges" {
		t.Errorf("user prompt not passed through")
	}
	if provider.lastReq.Temperature != 0.7 {
		t.Errorf("temperature not passed through")
	}
	if provider.lastReq.MaxTokens != 2048 {
		t.Errorf("max tokens not passed through")
	}
}

func TestRouterSkipsUnavailableOllamaProvider(t *testing.T) {
	google := &stubProvider{name: "google", resp: &CompletionResponse{Content: "from google", Model: "gemini-flash"}}

	// Only google in provider map — ollama is referenced in route but not available
	providers := map[string]Provider{"google": google}
	routes := map[ModelUseCase]RouteConfig{
		UseIntent: {Primary: "ollama:qwen2.5:3b-instruct", Fallback: "google:gemini-flash"},
	}

	router := NewModelRouter(providers, routes, nil)
	resp, err := router.Complete(context.Background(), ModelRequest{UseCase: UseIntent, Prompt: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Provider != "google" {
		t.Errorf("expected google fallback, got %s", resp.Provider)
	}
}

func TestParseRoutesYAML(t *testing.T) {
	yaml := []byte(`
models:
  intent:
    primary: ollama:qwen2.5:3b-instruct
    fallback: google:gemini-flash
    max_cost_usd: 0.0001
  narration:
    primary: google:gemini-flash
    fallback: anthropic:haiku
    max_cost_usd: 0.002
`)
	routes, err := ParseRoutesYAML(yaml)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(routes))
	}
	intentRoute := routes[UseIntent]
	if intentRoute.Primary != "ollama:qwen2.5:3b-instruct" {
		t.Errorf("intent primary = %q, want ollama:qwen2.5:3b-instruct", intentRoute.Primary)
	}
	if intentRoute.Fallback != "google:gemini-flash" {
		t.Errorf("intent fallback = %q, want google:gemini-flash", intentRoute.Fallback)
	}
	if intentRoute.MaxCostUSD != 0.0001 {
		t.Errorf("intent max cost = %v, want 0.0001", intentRoute.MaxCostUSD)
	}
	narrationRoute := routes[UseNarration]
	if narrationRoute.Primary != "google:gemini-flash" {
		t.Errorf("narration primary = %q, want google:gemini-flash", narrationRoute.Primary)
	}
}

func TestParseRoutesYAMLEmpty(t *testing.T) {
	routes, err := ParseRoutesYAML([]byte("models:\n"))
	if err != nil {
		t.Fatal(err)
	}
	if routes != nil {
		t.Errorf("expected nil routes for empty models, got %v", routes)
	}
}

func TestParseProviderRef(t *testing.T) {
	tests := []struct {
		ref      string
		wantProv string
		wantModel string
	}{
		{"google:gemini-flash", "google", "gemini-flash"},
		{"anthropic:haiku", "anthropic", "haiku"},
		{"ollama:qwen2.5:3b-instruct", "ollama", "qwen2.5:3b-instruct"},
		{"google", "google", ""},
	}
	for _, tt := range tests {
		prov, model := parseProviderRef(tt.ref)
		if prov != tt.wantProv || model != tt.wantModel {
			t.Errorf("parseProviderRef(%q) = (%q, %q), want (%q, %q)", tt.ref, prov, model, tt.wantProv, tt.wantModel)
		}
	}
}
