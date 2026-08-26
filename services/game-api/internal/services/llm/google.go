package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type GoogleProvider struct {
	apiKey string
	model  string
	config Config
}

func NewGoogleProvider(cfg Config) *GoogleProvider {
	model := cfg.Model
	if model == "" {
		model = "gemini-3.1-flash-lite"
	}
	return &GoogleProvider{
		apiKey: cfg.APIKey,
		model:  model,
		config: cfg,
	}
}

func (p *GoogleProvider) Name() string { return "google" }

func (p *GoogleProvider) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	model := req.Model
	if model == "" {
		model = p.model
	}
	temp := req.Temperature
	if temp == 0 {
		temp = p.config.Temperature
	}
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = p.config.MaxTokens
		if maxTokens == 0 {
			maxTokens = 2048
		}
	}

	body := googleRequest{
		Contents: []googleContent{
			{
				Parts: []googlePart{
					{Text: req.UserPrompt},
				},
			},
		},
		GenerationConfig: googleGenerationConfig{
			Temperature:    temp,
			MaxOutputTokens: maxTokens,
		},
	}

	if req.SystemPrompt != "" {
		body.SystemInstruction = &googleContent{
			Parts: []googlePart{
				{Text: req.SystemPrompt},
			},
		}
	}

	if req.JSONSchema != nil {
		body.GenerationConfig.ResponseMimeType = "application/json"
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, p.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("google request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("google API error %d: %s", resp.StatusCode, string(respBody))
	}

	var genResp googleResponse
	if err := json.Unmarshal(respBody, &genResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	if len(genResp.Candidates) == 0 || len(genResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("google returned no candidates (finishReason: %s)", genResp.Candidates[0].FinishReason)
	}

	if genResp.Candidates[0].FinishReason == "MAX_TOKENS" {
		return nil, fmt.Errorf("google response truncated (MAX_TOKENS) — output used all %d tokens", genResp.UsageMetadata.CandidatesTokenCount)
	}

	return &CompletionResponse{
		Content:      genResp.Candidates[0].Content.Parts[0].Text,
		Model:        genResp.ModelVersion,
		InputTokens:  genResp.UsageMetadata.PromptTokenCount,
		OutputTokens: genResp.UsageMetadata.CandidatesTokenCount,
	}, nil
}

type googlePart struct {
	Text string `json:"text"`
}

type googleContent struct {
	Parts []googlePart `json:"parts"`
}

type googleGenerationConfig struct {
	Temperature      float64 `json:"temperature"`
	MaxOutputTokens  int     `json:"maxOutputTokens"`
	ResponseMimeType string  `json:"responseMimeType,omitempty"`
}

type googleRequest struct {
	Contents          []googleContent         `json:"contents"`
	SystemInstruction *googleContent          `json:"systemInstruction,omitempty"`
	GenerationConfig  googleGenerationConfig  `json:"generationConfig"`
}

type googleResponse struct {
	Candidates []struct {
		Content      googleContent `json:"content"`
		FinishReason string        `json:"finishReason"`
	} `json:"candidates"`
	ModelVersion  string `json:"modelVersion"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}
