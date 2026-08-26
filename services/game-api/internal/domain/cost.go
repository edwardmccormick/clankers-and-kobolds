package domain

import (
	"time"
)

type ModelCostEvent struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId,omitempty"`
	CampaignID   string    `json:"campaignId,omitempty"`
	TurnID       string    `json:"turnId,omitempty"`
	UseCase      string    `json:"useCase"`
	Provider     string    `json:"provider"`
	Model        string    `json:"model"`
	InputTokens  int       `json:"inputTokens"`
	OutputTokens int       `json:"outputTokens"`
	CostUSD      float64   `json:"costUsd"`
	LatencyMS    int       `json:"latencyMs"`
	Success      bool      `json:"success"`
	ErrorType    string    `json:"errorType,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
}

type CostSummary struct {
	TotalCostUSD      float64 `json:"totalCostUsd"`
	TotalInputTokens  int     `json:"totalInputTokens"`
	TotalOutputTokens int     `json:"totalOutputTokens"`
	CallCount         int     `json:"callCount"`
}
