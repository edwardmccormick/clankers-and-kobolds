package llm

import (
	"context"
	"encoding/json"
	"log"
)

type EscalatingRouter struct {
	inner      ModelRouter
	maxRetries int
}

func NewEscalatingRouter(inner ModelRouter, maxRetries int) *EscalatingRouter {
	if maxRetries <= 0 {
		maxRetries = 1
	}
	return &EscalatingRouter{inner: inner, maxRetries: maxRetries}
}

func (r *EscalatingRouter) Complete(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	resp, err := r.inner.Complete(ctx, req)
	if err != nil {
		return resp, err
	}

	if req.JSONSchema == nil {
		return resp, nil
	}

	if json.Valid([]byte(resp.Text)) {
		return resp, nil
	}

	cleaned := CleanJSON(resp.Text)
	if json.Valid([]byte(cleaned)) {
		resp.Text = cleaned
		return resp, nil
	}

	// JSON invalid — escalate by retrying (the router's fallback chain handles model upgrade)
	for attempt := 0; attempt < r.maxRetries; attempt++ {
		log.Printf("escalation: JSON parse failure from %s:%s, retry %d/%d", resp.Provider, resp.Model, attempt+1, r.maxRetries)

		retryResp, retryErr := r.inner.Complete(ctx, req)
		if retryErr != nil {
			continue
		}

		if json.Valid([]byte(retryResp.Text)) {
			retryResp.Escalated = true
			retryResp.EscalationReason = string(TriggerJSONParseFailure)
			return retryResp, nil
		}

		cleaned = CleanJSON(retryResp.Text)
		if json.Valid([]byte(cleaned)) {
			retryResp.Text = cleaned
			retryResp.Escalated = true
			retryResp.EscalationReason = string(TriggerJSONParseFailure)
			return retryResp, nil
		}
	}

	// Return original response even if invalid — let caller handle
	resp.Escalated = true
	resp.EscalationReason = string(TriggerJSONParseFailure)
	return resp, nil
}
