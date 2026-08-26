package domain

import "time"

type GameMessage struct {
	ID          string         `json:"id"`
	TurnID      string         `json:"turnId"`
	Speaker     MessageSpeaker `json:"speaker"`
	SpeakerName string         `json:"speakerName,omitempty"`
	EntityID    string         `json:"entityId,omitempty"`
	Content     string         `json:"content"`
	Visibility  Visibility     `json:"visibility"`
	CreatedAt   time.Time      `json:"createdAt"`
}

type MessageSpeaker string

const (
	SpeakerSystem   MessageSpeaker = "system"
	SpeakerPlayer   MessageSpeaker = "player"
	SpeakerDM       MessageSpeaker = "dm"
	SpeakerNarrator MessageSpeaker = "narrator"
	SpeakerNPC      MessageSpeaker = "npc"
	SpeakerRules    MessageSpeaker = "rules"
	SpeakerDice     MessageSpeaker = "dice"
	SpeakerDebug    MessageSpeaker = "debug"
)

type Visibility string

const (
	VisibilityPlayer  Visibility = "player"
	VisibilityGMDebug Visibility = "gm_debug"
)
