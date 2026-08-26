package llm

import (
	"context"
	"fmt"
	"log"
	"time"
)

type ModelUseCase string

const (
	UseIntent       ModelUseCase = "intent"
	UseDMInquiry    ModelUseCase = "dm_inquiry"
	UseAdjudication ModelUseCase = "adjudication"
	UseNarration    ModelUseCase = "narration"
	UseNPCDialogue  ModelUseCase = "npc_dialogue"
	UseExpansion    ModelUseCase = "expansion"
	UseSummary      ModelUseCase = "summary"
	UseCritic       ModelUseCase = "critic"
	UseEmbedding         ModelUseCase = "embedding"
	UseAdventurePlanner  ModelUseCase = "adventure_planner"
	UseAdventureBuilder  ModelUseCase = "adventure_builder"
)

type ModelCapability string

const (
	CapJSON        ModelCapability = "json"
	CapToolUse     ModelCapability = "tool_use"
	CapLongContext ModelCapability = "long_context"
	CapCreative    ModelCapability = "creative"
	CapCheap       ModelCapability = "cheap"
	CapFast        ModelCapability = "fast"
	CapLocal       ModelCapability = "local"
)

type ModelRequest struct {
	UseCase      ModelUseCase    `json:"useCase"`
	System       string          `json:"system"`
	Prompt       string          `json:"prompt"`
	JSONSchema   any             `json:"jsonSchema,omitempty"`
	MaxTokens    int             `json:"maxTokens"`
	Temperature  float64         `json:"temperature"`
	RequiredCaps []ModelCapability `json:"requiredCaps,omitempty"`
	MaxCostUSD   float64         `json:"maxCostUsd,omitempty"`
	Complexity   string            `json:"complexity,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type ModelInfo struct {
	Provider      string         `json:"provider"`
	Model         string         `json:"model"`
	OllamaTimings *OllamaTimings `json:"ollamaTimings,omitempty"`
}

func (r *ModelResponse) Info() ModelInfo {
	return ModelInfo{Provider: r.Provider, Model: r.Model, OllamaTimings: r.OllamaTimings}
}

type ModelResponse struct {
	Text             string         `json:"text,omitempty"`
	JSON             []byte         `json:"json,omitempty"`
	Model            string         `json:"model"`
	Provider         string         `json:"provider"`
	UseCase          ModelUseCase   `json:"useCase"`
	InputTokens      int            `json:"inputTokens"`
	OutputTokens     int            `json:"outputTokens"`
	CostUSD          float64        `json:"costUsd"`
	LatencyMS        int            `json:"latencyMs"`
	Escalated        bool           `json:"escalated,omitempty"`
	EscalationReason string         `json:"escalationReason,omitempty"`
	OllamaTimings    *OllamaTimings `json:"ollamaTimings,omitempty"`
}

type EscalationConfig struct {
	MaxRetries     int     `yaml:"max_retries" json:"maxRetries"`
	EscalationTier string  `yaml:"escalation_tier" json:"escalationTier"`
}

type EscalationTrigger string

const (
	TriggerJSONParseFailure EscalationTrigger = "json_parse_failure"
	TriggerSchemaValidation EscalationTrigger = "schema_validation"
	TriggerLowConfidence    EscalationTrigger = "low_confidence"
)

type ModelRouter interface {
	Complete(ctx context.Context, req ModelRequest) (*ModelResponse, error)
}

type RouteConfig struct {
	Primary         string  `yaml:"primary" json:"primary"`
	Fallback        string  `yaml:"fallback" json:"fallback,omitempty"`
	SecondFallback  string  `yaml:"second_fallback" json:"secondFallback,omitempty"`
	MaxCostUSD      float64 `yaml:"max_cost_usd" json:"maxCostUsd,omitempty"`
}

type RouterConfig struct {
	Routes map[ModelUseCase]RouteConfig `yaml:"models" json:"models"`
}

type configRouter struct {
	providers map[string]Provider
	routes    map[ModelUseCase]RouteConfig
	fallback  Provider
}

func NewModelRouter(providers map[string]Provider, routes map[ModelUseCase]RouteConfig, fallback Provider) ModelRouter {
	return &configRouter{
		providers: providers,
		routes:    routes,
		fallback:  fallback,
	}
}

func (r *configRouter) Complete(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	route, hasRoute := r.routes[req.UseCase]

	start := time.Now()

	candidates := r.buildCandidates(route, hasRoute)
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no provider available for use case %q", req.UseCase)
	}

	legacyReq := CompletionRequest{
		SystemPrompt: req.System,
		UserPrompt:   req.Prompt,
		JSONSchema:   req.JSONSchema,
		Temperature:  req.Temperature,
		MaxTokens:    req.MaxTokens,
	}

	var lastErr error
	for i, c := range candidates {
		if c.model != "" {
			legacyReq.Model = c.model
		}
		resp, err := c.provider.Complete(ctx, legacyReq)
		if err != nil {
			lastErr = err
			label := "primary"
			if i == 1 {
				label = "fallback"
			} else if i > 1 {
				label = "second_fallback"
			}
			log.Printf("LLM %s %s:%s failed for %s: %v — trying next", label, c.provider.Name(), c.model, req.UseCase, err)
			continue
		}

		latency := time.Since(start)
		return &ModelResponse{
			Text:          resp.Content,
			Model:         resp.Model,
			Provider:      c.provider.Name(),
			UseCase:       req.UseCase,
			InputTokens:   resp.InputTokens,
			OutputTokens:  resp.OutputTokens,
			LatencyMS:     int(latency.Milliseconds()),
			OllamaTimings: resp.OllamaTimings,
		}, nil
	}

	return nil, fmt.Errorf("all providers failed for use case %q: %w", req.UseCase, lastErr)
}

type candidate struct {
	provider Provider
	model    string
}

func (r *configRouter) buildCandidates(route RouteConfig, hasRoute bool) []candidate {
	if !hasRoute {
		if r.fallback != nil {
			return []candidate{{provider: r.fallback}}
		}
		return nil
	}

	var candidates []candidate
	for _, ref := range []string{route.Primary, route.Fallback, route.SecondFallback} {
		if ref == "" {
			continue
		}
		provName, model := parseProviderRef(ref)
		if p, ok := r.providers[provName]; ok {
			candidates = append(candidates, candidate{provider: p, model: model})
		}
	}

	if len(candidates) == 0 && r.fallback != nil {
		candidates = append(candidates, candidate{provider: r.fallback})
	}
	return candidates
}

// parseProviderRef splits "google:gemini-flash" into ("google", "gemini-flash").
// A bare "google" returns ("google", "").
func parseProviderRef(ref string) (provider, model string) {
	for i, ch := range ref {
		if ch == ':' {
			return ref[:i], ref[i+1:]
		}
	}
	return ref, ""
}
