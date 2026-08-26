package domain

import "time"

type DMContract struct {
	ID             string          `json:"id"`
	CampaignID     string          `json:"campaignId"`
	SceneID        string          `json:"sceneId"`
	Scope          string          `json:"scope"`
	ExpiresOn      ContractExpiry  `json:"expiresOn"`
	PlayerPrompt   string          `json:"playerPrompt"`
	DMResponse     string          `json:"dmResponse"`
	ProposedChecks []ProposedCheck `json:"proposedChecks"`
	Constraints    []string        `json:"constraints"`
	Caveats        []string        `json:"caveats"`
	Active         bool            `json:"active"`
	CreatedAt      time.Time       `json:"createdAt"`
}

type ContractExpiry string

const (
	ExpiryNextTurn    ContractExpiry = "next_turn"
	ExpirySceneChange ContractExpiry = "scene_change"
	ExpiryManual      ContractExpiry = "manual"
)

type ProposedCheck struct {
	Ability    string `json:"ability"`
	Skill      string `json:"skill,omitempty"`
	DC         int    `json:"dc,omitempty"`
	Difficulty string `json:"difficulty"`
	Rationale  string `json:"rationale"`
}
