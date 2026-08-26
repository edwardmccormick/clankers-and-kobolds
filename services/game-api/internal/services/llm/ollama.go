package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

var ollamaClient = &http.Client{
	Timeout: 5 * time.Minute,
}

type OllamaProvider struct {
	baseURL string
	model   string
}

func NewOllamaProvider(baseURL, model string) *OllamaProvider {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "qwen2.5:3b-instruct"
	}
	return &OllamaProvider{baseURL: baseURL, model: model}
}

func (p *OllamaProvider) Name() string { return "ollama" }

func (p *OllamaProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = p.model
	}

	body := ollamaRequest{
		Model:     model,
		Prompt:    req.UserPrompt,
		Stream:    false,
		KeepAlive: "30m",
	}

	if req.SystemPrompt != "" {
		body.System = req.SystemPrompt
	}

	if req.JSONSchema != nil {
		body.Format = "json"
	}

	if req.Temperature > 0 {
		body.Options.Temperature = req.Temperature
	}
	if req.MaxTokens > 0 {
		body.Options.NumPredict = req.MaxTokens
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/api/generate", p.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := ollamaClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("ollama request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(respBody))
	}

	var genResp ollamaResponse
	if err := json.Unmarshal(respBody, &genResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if genResp.Response == "" {
		return nil, fmt.Errorf("ollama returned empty response for model %q — is the model pulled? try: ollama pull %s", model, model)
	}

	loadMs := genResp.LoadDuration / 1e6
	promptMs := genResp.PromptEvalDuration / 1e6
	evalMs := genResp.EvalDuration / 1e6
	totalMs := genResp.TotalDuration / 1e6
	log.Printf("Ollama [%s] timings: load=%dms prompt_eval=%dms eval=%dms total=%dms (tokens: in=%d out=%d)",
		model, loadMs, promptMs, evalMs, totalMs, genResp.PromptEvalCount, genResp.EvalCount)

	return &CompletionResponse{
		Content:      genResp.Response,
		Model:        genResp.Model,
		InputTokens:  genResp.PromptEvalCount,
		OutputTokens: genResp.EvalCount,
		OllamaTimings: &OllamaTimings{
			LoadMs:       loadMs,
			PromptEvalMs: promptMs,
			EvalMs:       evalMs,
			TotalMs:      totalMs,
		},
	}, nil
}

func OllamaHealthCheck(baseURL string) error {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	resp, err := http.Get(fmt.Sprintf("%s/api/tags", baseURL))
	if err != nil {
		return fmt.Errorf("ollama not reachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("ollama health check failed: status %d", resp.StatusCode)
	}
	return nil
}

// OllamaModelReady checks whether a specific model is available locally.
func OllamaModelReady(baseURL, model string) error {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	body, _ := json.Marshal(map[string]string{"model": model})
	resp, err := http.Post(fmt.Sprintf("%s/api/show", baseURL), "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("ollama not reachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return fmt.Errorf("model %q not found — run: ollama pull %s", model, model)
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("ollama model check failed: status %d", resp.StatusCode)
	}
	return nil
}

// OllamaWarmup sends a tiny prompt to force the model into memory.
// Runs in the background so it doesn't block server startup.
func OllamaWarmup(baseURL, model string) {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	go func() {
		log.Printf("Ollama: warming up model %s (loading into memory)...", model)
		start := time.Now()
		body, _ := json.Marshal(ollamaRequest{
			Model:     model,
			Prompt:    "hello",
			Stream:    false,
			KeepAlive: "-1",
			Options: ollamaOptions{
				NumPredict: 1,
			},
		})
		resp, err := ollamaClient.Post(fmt.Sprintf("%s/api/generate", baseURL), "application/json", bytes.NewReader(body))
		if err != nil {
			log.Printf("Ollama: warmup failed: %v", err)
			return
		}
		resp.Body.Close()
		log.Printf("Ollama: model %s ready (warmup took %s)", model, time.Since(start).Round(time.Millisecond))
	}()
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

type ollamaRequest struct {
	Model     string        `json:"model"`
	Prompt    string        `json:"prompt"`
	System    string        `json:"system,omitempty"`
	Format    string        `json:"format,omitempty"`
	Stream    bool          `json:"stream"`
	Options   ollamaOptions `json:"options,omitempty"`
	KeepAlive string        `json:"keep_alive,omitempty"`
}

type ollamaResponse struct {
	Model              string `json:"model"`
	Response           string `json:"response"`
	Done               bool   `json:"done"`
	PromptEvalCount    int    `json:"prompt_eval_count"`
	EvalCount          int    `json:"eval_count"`
	LoadDuration       int64  `json:"load_duration"`
	PromptEvalDuration int64  `json:"prompt_eval_duration"`
	EvalDuration       int64  `json:"eval_duration"`
	TotalDuration      int64  `json:"total_duration"`
}
