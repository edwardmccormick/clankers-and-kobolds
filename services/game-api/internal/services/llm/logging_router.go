package llm

import (
	"context"
	"log"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// CostRecorder persists cost events. Matches repository.CostEventRepo.Record.
type CostRecorder interface {
	Record(ctx context.Context, e *domain.ModelCostEvent) error
}

// LoggingRouter wraps a ModelRouter, recording a ModelCostEvent for every call.
type LoggingRouter struct {
	inner    ModelRouter
	recorder CostRecorder
	pricing  map[string]TokenPricing
}

type TokenPricing struct {
	InputPer1M  float64
	OutputPer1M float64
}

func NewLoggingRouter(inner ModelRouter, recorder CostRecorder) *LoggingRouter {
	return &LoggingRouter{
		inner:    inner,
		recorder: recorder,
		pricing:  defaultPricing(),
	}
}

func (r *LoggingRouter) Complete(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	start := time.Now()
	resp, err := r.inner.Complete(ctx, req)
	latency := time.Since(start)

	event := &domain.ModelCostEvent{
		UseCase:   string(req.UseCase),
		LatencyMS: int(latency.Milliseconds()),
	}

	if resp != nil {
		event.Provider = resp.Provider
		event.Model = resp.Model
		event.InputTokens = resp.InputTokens
		event.OutputTokens = resp.OutputTokens
		event.CostUSD = r.estimateCost(resp.Model, resp.InputTokens, resp.OutputTokens)
		event.Success = true

		resp.CostUSD = event.CostUSD
		resp.LatencyMS = int(latency.Milliseconds())
	}

	if err != nil {
		event.Success = false
		event.ErrorType = err.Error()
		if len(event.ErrorType) > 200 {
			event.ErrorType = event.ErrorType[:200]
		}
	}

	if recErr := r.recorder.Record(ctx, event); recErr != nil {
		log.Printf("cost event recording failed: %v", recErr)
	}

	return resp, err
}

func (r *LoggingRouter) estimateCost(model string, inputTokens, outputTokens int) float64 {
	p, ok := r.pricing[model]
	if !ok {
		p = r.pricing["default"]
	}
	return (float64(inputTokens)/1_000_000)*p.InputPer1M +
		(float64(outputTokens)/1_000_000)*p.OutputPer1M
}

func defaultPricing() map[string]TokenPricing {
	return map[string]TokenPricing{
		"gemini-2.0-flash-lite":         {InputPer1M: 0.075, OutputPer1M: 0.30},
		"gemini-2.0-flash":              {InputPer1M: 0.10, OutputPer1M: 0.40},
		"gemini-2.5-pro-preview-06-05":  {InputPer1M: 1.25, OutputPer1M: 10.00},
		"claude-haiku-4-5-20251001":     {InputPer1M: 0.80, OutputPer1M: 4.00},
		"claude-sonnet-4-5-20250514":    {InputPer1M: 3.00, OutputPer1M: 15.00},
		"gpt-4o-mini":                   {InputPer1M: 0.15, OutputPer1M: 0.60},
		"gpt-4o":                        {InputPer1M: 2.50, OutputPer1M: 10.00},
		"amazon.nova-micro-v1:0":        {InputPer1M: 0.035, OutputPer1M: 0.14},
		"amazon.nova-lite-v1:0":         {InputPer1M: 0.06, OutputPer1M: 0.24},
		"amazon.nova-pro-v1:0":          {InputPer1M: 0.80, OutputPer1M: 3.20},
		"gpt-5.5":                       {InputPer1M: 2.00, OutputPer1M: 8.00},
		"gpt-5.5-mini":                  {InputPer1M: 0.30, OutputPer1M: 1.20},
		"deepseek-v4-flash":             {InputPer1M: 0.27, OutputPer1M: 1.10},
		"default":                       {InputPer1M: 0.50, OutputPer1M: 2.00},
	}
}
