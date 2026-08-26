package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaProviderSendsCorrectRequest(t *testing.T) {
	var received ollamaRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&received)
		json.NewEncoder(w).Encode(ollamaResponse{
			Model:           "qwen2.5:3b-instruct",
			Response:        "hello",
			Done:            true,
			PromptEvalCount: 50,
			EvalCount:       10,
		})
	}))
	defer server.Close()

	p := NewOllamaProvider(server.URL, "qwen2.5:3b-instruct")
	resp, err := p.Complete(context.Background(), CompletionRequest{
		SystemPrompt: "be helpful",
		UserPrompt:   "say hello",
		Temperature:  0.5,
		MaxTokens:    256,
	})
	if err != nil {
		t.Fatal(err)
	}

	if received.Model != "qwen2.5:3b-instruct" {
		t.Errorf("model = %q, want qwen2.5:3b-instruct", received.Model)
	}
	if received.System != "be helpful" {
		t.Errorf("system = %q, want 'be helpful'", received.System)
	}
	if received.Prompt != "say hello" {
		t.Errorf("prompt = %q, want 'say hello'", received.Prompt)
	}
	if received.Options.Temperature != 0.5 {
		t.Errorf("temperature = %f, want 0.5", received.Options.Temperature)
	}
	if received.Options.NumPredict != 256 {
		t.Errorf("num_predict = %d, want 256", received.Options.NumPredict)
	}
	if received.Stream {
		t.Error("expected stream=false")
	}

	if resp.Content != "hello" {
		t.Errorf("content = %q, want 'hello'", resp.Content)
	}
	if resp.InputTokens != 50 {
		t.Errorf("input tokens = %d, want 50", resp.InputTokens)
	}
	if resp.OutputTokens != 10 {
		t.Errorf("output tokens = %d, want 10", resp.OutputTokens)
	}
}

func TestOllamaProviderJSONMode(t *testing.T) {
	var received ollamaRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&received)
		json.NewEncoder(w).Encode(ollamaResponse{
			Model:    "qwen2.5:3b-instruct",
			Response: `{"action":"move"}`,
			Done:     true,
		})
	}))
	defer server.Close()

	p := NewOllamaProvider(server.URL, "qwen2.5:3b-instruct")
	_, err := p.Complete(context.Background(), CompletionRequest{
		UserPrompt: "parse intent",
		JSONSchema: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if received.Format != "json" {
		t.Errorf("format = %q, want 'json'", received.Format)
	}
}

func TestOllamaProviderModelOverride(t *testing.T) {
	var received ollamaRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&received)
		json.NewEncoder(w).Encode(ollamaResponse{Model: "llama3", Response: "ok", Done: true})
	}))
	defer server.Close()

	p := NewOllamaProvider(server.URL, "qwen2.5:3b-instruct")
	_, err := p.Complete(context.Background(), CompletionRequest{
		UserPrompt: "test",
		Model:      "llama3",
	})
	if err != nil {
		t.Fatal(err)
	}
	if received.Model != "llama3" {
		t.Errorf("model = %q, want 'llama3'", received.Model)
	}
}

func TestOllamaProviderAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte(`{"error":"model not found"}`))
	}))
	defer server.Close()

	p := NewOllamaProvider(server.URL, "nonexistent")
	_, err := p.Complete(context.Background(), CompletionRequest{UserPrompt: "test"})
	if err == nil {
		t.Fatal("expected error for 404")
	}
}

func TestOllamaHealthCheckSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{"models": []any{}})
	}))
	defer server.Close()

	if err := OllamaHealthCheck(server.URL); err != nil {
		t.Errorf("expected success, got %v", err)
	}
}

func TestOllamaHealthCheckFailure(t *testing.T) {
	if err := OllamaHealthCheck("http://localhost:1"); err == nil {
		t.Error("expected error for unreachable ollama")
	}
}

func TestOllamaProviderName(t *testing.T) {
	p := NewOllamaProvider("", "")
	if p.Name() != "ollama" {
		t.Errorf("name = %q, want 'ollama'", p.Name())
	}
}
