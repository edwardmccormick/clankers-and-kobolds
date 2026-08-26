package domain

import "time"

type Turn struct {
	ID          string    `json:"id"`
	CampaignID  string    `json:"campaignId"`
	CharacterID string    `json:"characterId"`
	SceneID     string    `json:"sceneId"`
	Say         string    `json:"say,omitempty"`
	Do          string    `json:"do,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type SubmitTurnRequest struct {
	CampaignID  string          `json:"campaignId"`
	CharacterID string          `json:"characterId"`
	SceneID     string          `json:"sceneId"`
	Say         string          `json:"say,omitempty"`
	Do          string          `json:"do,omitempty"`
	Meta        *SubmitTurnMeta `json:"meta,omitempty"`
}

type SubmitTurnMeta struct {
	PlayerIntent  string `json:"playerIntent,omitempty"`
	RequestedTone string `json:"requestedTone,omitempty"`
}

type SubmitTurnResponse struct {
	TurnID           string            `json:"turnId"`
	Messages         []GameMessage     `json:"messages"`
	ScenePatch       map[string]any    `json:"scenePatch,omitempty"`
	CharacterPatch   map[string]any    `json:"characterPatch,omitempty"`
	RollEvents       []RollEvent       `json:"rollEvents"`
	StateEvents      []StateEvent      `json:"stateEvents"`
	SuggestedActions []SuggestedAction `json:"suggestedActions,omitempty"`
}

type SuggestedAction struct {
	Label       string `json:"label"`
	Description string `json:"description"`
	ActionType  string `json:"actionType"`
}
