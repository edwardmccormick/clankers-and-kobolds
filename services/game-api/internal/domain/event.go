package domain

import (
	"encoding/json"
	"time"
)

type RollEvent struct {
	ID         string     `json:"id"`
	TurnID     string     `json:"turnId"`
	Formula    string     `json:"formula"`
	Rolls      []int      `json:"rolls"`
	Modifier   int        `json:"modifier"`
	Total      int        `json:"total"`
	Natural    *int       `json:"natural,omitempty"`
	Visibility Visibility `json:"visibility"`
	Purpose    string     `json:"purpose"`
	CreatedAt  time.Time  `json:"createdAt"`
}

type StateEvent struct {
	ID        string         `json:"id"`
	TurnID    string         `json:"turnId"`
	Type      StateEventType `json:"type"`
	EntityID  string         `json:"entityId,omitempty"`
	ObjectID  string         `json:"objectId,omitempty"`
	Before    map[string]any `json:"before,omitempty"`
	After     map[string]any `json:"after,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
}

type StateEventType string

const (
	StateEntityMoved          StateEventType = "entity_moved"
	StateHPChanged            StateEventType = "hp_changed"
	StateObjectChanged        StateEventType = "object_state_changed"
	StateDispositionChanged   StateEventType = "npc_disposition_changed"
	StateConditionAdded       StateEventType = "condition_added"
	StateConditionRemoved     StateEventType = "condition_removed"
	StateClockAdvanced        StateEventType = "clock_advanced"
	StateSceneChanged         StateEventType = "scene_changed"
	StateEntityDeparted       StateEventType = "entity_departed"
	StateZoneCreated          StateEventType = "zone_created"
	StateZoneAssigned         StateEventType = "zone_assigned"
)

type GameEvent struct {
	ID        string          `json:"id"`
	TurnID    string          `json:"turnId"`
	Type      GameEventType   `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"createdAt"`
}

type GameEventType string

const (
	EventPlayerSubmittedTurn   GameEventType = "player_submitted_turn"
	EventIntentParsed          GameEventType = "intent_parsed"
	EventRollRequested         GameEventType = "roll_requested"
	EventDiceRolled            GameEventType = "dice_rolled"
	EventCheckResolved         GameEventType = "check_resolved"
	EventEntityMoved           GameEventType = "entity_moved"
	EventHPChanged             GameEventType = "hp_changed"
	EventObjectStateChanged    GameEventType = "object_state_changed"
	EventNPCDispositionChanged GameEventType = "npc_disposition_changed"
	EventMemoryCreated         GameEventType = "memory_created"
	EventSceneChanged          GameEventType = "scene_changed"
	EventNarrationGenerated    GameEventType = "narration_generated"
	EventAdjudicationPlanned   GameEventType = "adjudication_planned"
)

type MemoryEntry struct {
	ID         string    `json:"id"`
	CampaignID string    `json:"campaignId"`
	TurnID     string    `json:"turnId"`
	Type       string    `json:"type"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"createdAt"`
}
