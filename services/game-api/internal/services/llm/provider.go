package llm

import (
	"context"
	"fmt"
	"strings"
)

type CompletionRequest struct {
	SystemPrompt string
	UserPrompt   string
	JSONSchema   any
	Model        string
	Temperature  float64
	MaxTokens    int
}

type OllamaTimings struct {
	LoadMs       int64 `json:"loadMs"`
	PromptEvalMs int64 `json:"promptEvalMs"`
	EvalMs       int64 `json:"evalMs"`
	TotalMs      int64 `json:"totalMs"`
}

type CompletionResponse struct {
	Content       string
	Model         string
	InputTokens   int
	OutputTokens  int
	OllamaTimings *OllamaTimings
}

type Provider interface {
	Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error)
	Name() string
}

type Config struct {
	Provider    string
	APIKey      string
	Model       string
	Temperature float64
	MaxTokens   int
}

func CleanJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		if i := strings.Index(s, "\n"); i != -1 {
			s = s[i+1:]
		}
		if j := strings.LastIndex(s, "```"); j != -1 {
			s = s[:j]
		}
		s = strings.TrimSpace(s)
	}
	return s
}

func NewProvider(cfg Config) (Provider, error) {
	switch cfg.Provider {
	case "openai":
		return NewOpenAIProvider(cfg), nil
	case "anthropic":
		return NewAnthropicProvider(cfg), nil
	case "google":
		return NewGoogleProvider(cfg), nil
	case "deepseek":
		return NewDeepSeekProvider(cfg), nil
	case "bedrock":
		return NewBedrockProvider(cfg.Model), nil
	default:
		return nil, fmt.Errorf("unknown LLM provider: %q", cfg.Provider)
	}
}
