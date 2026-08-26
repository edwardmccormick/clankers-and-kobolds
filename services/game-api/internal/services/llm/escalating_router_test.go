package llm

import (
	"context"
	"testing"
)

type sequenceRouter struct {
	responses []*ModelResponse
	errors    []error
	idx       int
}

func (r *sequenceRouter) Complete(_ context.Context, _ ModelRequest) (*ModelResponse, error) {
	if r.idx >= len(r.responses) {
		r.idx++
		return nil, r.errors[len(r.errors)-1]
	}
	resp := r.responses[r.idx]
	var err error
	if r.idx < len(r.errors) {
		err = r.errors[r.idx]
	}
	r.idx++
	return resp, err
}

func TestEscalatingRouterValidJSON(t *testing.T) {
	inner := &sequenceRouter{
		responses: []*ModelResponse{{Text: `{"action":"move"}`, Provider: "google", Model: "flash"}},
		errors:    []error{nil},
	}

	router := NewEscalatingRouter(inner, 1)
	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase:    UseIntent,
		Prompt:     "test",
		JSONSchema: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Escalated {
		t.Error("should not escalate valid JSON")
	}
}

func TestEscalatingRouterInvalidThenValid(t *testing.T) {
	inner := &sequenceRouter{
		responses: []*ModelResponse{
			{Text: "not json {broken", Provider: "cheap", Model: "small"},
			{Text: `{"action":"move"}`, Provider: "cheap", Model: "small"},
		},
		errors: []error{nil, nil},
	}

	router := NewEscalatingRouter(inner, 1)
	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase:    UseIntent,
		Prompt:     "test",
		JSONSchema: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Escalated {
		t.Error("should be marked as escalated")
	}
	if resp.EscalationReason != string(TriggerJSONParseFailure) {
		t.Errorf("reason = %q, want json_parse_failure", resp.EscalationReason)
	}
	if resp.Text != `{"action":"move"}` {
		t.Errorf("text = %q, want valid JSON", resp.Text)
	}
}

func TestEscalatingRouterNoEscalationWithoutSchema(t *testing.T) {
	inner := &sequenceRouter{
		responses: []*ModelResponse{{Text: "not json", Provider: "p", Model: "m"}},
		errors:    []error{nil},
	}

	router := NewEscalatingRouter(inner, 1)
	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase: UseNarration,
		Prompt:  "narrate this",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Escalated {
		t.Error("should not escalate when no JSON schema requested")
	}
}

func TestEscalatingRouterMaxRetries(t *testing.T) {
	inner := &sequenceRouter{
		responses: []*ModelResponse{
			{Text: "broken1", Provider: "p", Model: "m"},
			{Text: "broken2", Provider: "p", Model: "m"},
			{Text: "broken3", Provider: "p", Model: "m"},
		},
		errors: []error{nil, nil, nil},
	}

	router := NewEscalatingRouter(inner, 2)
	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase:    UseIntent,
		Prompt:     "test",
		JSONSchema: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.Escalated {
		t.Error("should be escalated after max retries")
	}
	if inner.idx != 3 {
		t.Errorf("expected 3 calls (1 original + 2 retries), got %d", inner.idx)
	}
}

func TestEscalatingRouterCleansMarkdownJSON(t *testing.T) {
	inner := &sequenceRouter{
		responses: []*ModelResponse{
			{Text: "```json\n{\"action\":\"move\"}\n```", Provider: "p", Model: "m"},
		},
		errors: []error{nil},
	}

	router := NewEscalatingRouter(inner, 1)
	resp, err := router.Complete(context.Background(), ModelRequest{
		UseCase:    UseIntent,
		Prompt:     "test",
		JSONSchema: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Escalated {
		t.Error("should not escalate — cleaned JSON is valid")
	}
	if resp.Text != `{"action":"move"}` {
		t.Errorf("text = %q, want cleaned JSON", resp.Text)
	}
}
