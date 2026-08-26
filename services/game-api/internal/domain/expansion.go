package domain

import "time"

type SeedKind string

const (
	SeedNPCBackstory    SeedKind = "npc_backstory"
	SeedNearbyLocation  SeedKind = "nearby_location"
	SeedFactionResponse SeedKind = "faction_response"
	SeedRumor           SeedKind = "rumor"
	SeedSideQuest       SeedKind = "side_quest"
)

type ExpansionSeed struct {
	ID          string            `json:"id"`
	CampaignID  string            `json:"campaignId"`
	Kind        SeedKind          `json:"kind"`
	Trigger     string            `json:"trigger"`
	ConnectsTo  map[string]string `json:"connectsTo"`
	Tone        string            `json:"tone"`
	Constraints []string          `json:"constraints"`
	Used        bool              `json:"used"`
	CreatedAt   time.Time         `json:"createdAt"`
}

type DiscoveryMode string

const (
	DiscoveryAutomatic    DiscoveryMode = "automatic"
	DiscoveryOnInspection DiscoveryMode = "on_inspection"
	DiscoveryOnCheck      DiscoveryMode = "on_check"
	DiscoveryFailForward  DiscoveryMode = "fail_forward"
	DiscoveryOptional     DiscoveryMode = "optional"
)

type ClueImportance string

const (
	ClueCritical ClueImportance = "critical"
	ClueUseful   ClueImportance = "useful"
	ClueOptional ClueImportance = "optional"
)

type Clue struct {
	ID             string         `json:"id"`
	CampaignID     string         `json:"campaignId"`
	SceneID        string         `json:"sceneId,omitempty"`
	Description    string         `json:"description"`
	RevealsFactID  string         `json:"revealsFactId,omitempty"`
	Importance     ClueImportance `json:"importance"`
	DiscoveryMode  DiscoveryMode  `json:"discoveryMode"`
	PrimaryMethod  string         `json:"primaryMethod"`
	BackupMethods  []string       `json:"backupMethods"`
	FailureOutcome string         `json:"failureOutcome"`
	Discovered     bool           `json:"discovered"`
	CreatedAt      time.Time      `json:"createdAt"`
}

type ResolutionMode string

const (
	ResModeAutoSuccess         ResolutionMode = "automatic_success"
	ResModeAutoSuccessWithCost ResolutionMode = "automatic_success_with_cost"
	ResModeSuccessAtCost       ResolutionMode = "success_at_cost"
	ResModePartialSuccess      ResolutionMode = "partial_success"
	ResModeFailForward         ResolutionMode = "fail_forward"
	ResModeHardFailure         ResolutionMode = "hard_failure"
	ResModeBlocked             ResolutionMode = "blocked"
	ResModeRequiresResource    ResolutionMode = "requires_resource"
	ResModeRequiresChoice      ResolutionMode = "requires_choice"
	ResModeRequiresTime        ResolutionMode = "requires_time"
	ResModeRequiresHelp        ResolutionMode = "requires_help"
	ResModeRequiresTool        ResolutionMode = "requires_tool"
	ResModeRequiresRoll        ResolutionMode = "requires_roll"
)
