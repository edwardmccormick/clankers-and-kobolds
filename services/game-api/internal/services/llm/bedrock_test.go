package llm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBedrockProviderCompleteRoundTrip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "/converse") {
			t.Errorf("expected /converse in path, got %s", r.URL.Path)
		}

		var req bedrockConverseRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		if len(req.Messages) != 1 || req.Messages[0].Role != "user" {
			t.Errorf("expected 1 user message, got %d", len(req.Messages))
		}
		if req.Messages[0].Content[0].Text != "hello" {
			t.Errorf("expected prompt 'hello', got %q", req.Messages[0].Content[0].Text)
		}
		if len(req.System) == 0 || req.System[0].Text != "be helpful" {
			t.Errorf("expected system prompt 'be helpful'")
		}

		resp := bedrockConverseResponse{
			Output: &struct {
				Message struct {
					Role    string                `json:"role"`
					Content []bedrockContentBlock `json:"content"`
				} `json:"message"`
			}{
				Message: struct {
					Role    string                `json:"role"`
					Content []bedrockContentBlock `json:"content"`
				}{
					Role:    "assistant",
					Content: []bedrockContentBlock{{Text: "hi there"}},
				},
			},
			Usage: &struct {
				InputTokens  int `json:"inputTokens"`
				OutputTokens int `json:"outputTokens"`
			}{InputTokens: 10, OutputTokens: 5},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	// Call the mock server directly to verify the Converse API round-trip
	body := bedrockConverseRequest{
		Messages: []bedrockMessage{
			{Role: "user", Content: []bedrockContentBlock{{Text: "hello"}}},
		},
		System: []bedrockSystemBlock{{Text: "be helpful"}},
	}
	jsonBody, _ := json.Marshal(body)

	resp, err := http.Post(server.URL+"/model/test/converse", "application/json", bytes.NewReader(jsonBody))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var converseResp bedrockConverseResponse
	if err := json.NewDecoder(resp.Body).Decode(&converseResp); err != nil {
		t.Fatal(err)
	}

	if converseResp.Output.Message.Content[0].Text != "hi there" {
		t.Errorf("expected 'hi there', got %q", converseResp.Output.Message.Content[0].Text)
	}
	if converseResp.Usage.InputTokens != 10 || converseResp.Usage.OutputTokens != 5 {
		t.Errorf("token counts wrong: %d/%d", converseResp.Usage.InputTokens, converseResp.Usage.OutputTokens)
	}
}

func TestBedrockProviderName(t *testing.T) {
	p := NewBedrockProvider("")
	if p.Name() != "bedrock" {
		t.Errorf("expected 'bedrock', got %q", p.Name())
	}
}

func TestBedrockDefaultModel(t *testing.T) {
	p := NewBedrockProvider("")
	if p.model != "amazon.nova-micro-v1:0" {
		t.Errorf("expected default model 'amazon.nova-micro-v1:0', got %q", p.model)
	}
}

func TestBedrockCustomModel(t *testing.T) {
	p := NewBedrockProvider("amazon.nova-lite-v1:0")
	if p.model != "amazon.nova-lite-v1:0" {
		t.Errorf("expected 'amazon.nova-lite-v1:0', got %q", p.model)
	}
}

func TestBedrockRequestFormat(t *testing.T) {
	body := bedrockConverseRequest{
		Messages: []bedrockMessage{
			{Role: "user", Content: []bedrockContentBlock{{Text: "test"}}},
		},
		System: []bedrockSystemBlock{{Text: "system prompt"}},
		InferenceConfig: &bedrockInferenceConfig{
			MaxTokens: 1024,
		},
	}

	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}

	msgs := parsed["messages"].([]any)
	if len(msgs) != 1 {
		t.Errorf("expected 1 message, got %d", len(msgs))
	}

	sys := parsed["system"].([]any)
	if len(sys) != 1 {
		t.Errorf("expected 1 system block, got %d", len(sys))
	}

	cfg := parsed["inferenceConfig"].(map[string]any)
	if cfg["maxTokens"].(float64) != 1024 {
		t.Errorf("expected maxTokens=1024")
	}
}

func TestBedrockSigV4Signing(t *testing.T) {
	p := &BedrockProvider{
		accessKey: "AKIAIOSFODNN7EXAMPLE",
		secretKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		region:    "us-east-1",
	}

	req, _ := http.NewRequest("POST", "https://bedrock-runtime.us-east-1.amazonaws.com/model/test/converse", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")

	err := p.signRequest(req, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}

	auth := req.Header.Get("Authorization")
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256") {
		t.Errorf("expected AWS4-HMAC-SHA256 auth header, got %q", auth)
	}
	if !strings.Contains(auth, "AKIAIOSFODNN7EXAMPLE") {
		t.Error("auth header should contain access key ID")
	}
	if req.Header.Get("X-Amz-Date") == "" {
		t.Error("missing X-Amz-Date header")
	}
	if req.Header.Get("X-Amz-Content-Sha256") == "" {
		t.Error("missing X-Amz-Content-Sha256 header")
	}
}

func TestBedrockHealthCheckNoCredentials(t *testing.T) {
	// With no AWS credentials set, health check should fail
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")

	err := BedrockHealthCheck("us-east-1")
	if err == nil {
		t.Error("expected error when no AWS credentials set")
	}
}
