package domain

type ProceduralRequest struct {
	CampaignID    string   `json:"campaignId"`
	SceneID       string   `json:"sceneId"`
	Reason        string   `json:"reason"`
	PlayerIntent  string   `json:"playerIntent"`
	Tone          string   `json:"tone"`
	OpenLoops     []string `json:"openLoops"`
	KnownFacts    []string `json:"knownFacts"`
	HiddenFacts   []string `json:"hiddenFacts"`
	AvailableSeeds []string `json:"availableSeeds"`
	Constraints   []string `json:"constraints"`
	ForbiddenMoves []string `json:"forbiddenMoves"`
}

type ProposalKind string

const (
	ProposalScene       ProposalKind = "propose_scene"
	ProposalNPC         ProposalKind = "propose_npc"
	ProposalLocation    ProposalKind = "propose_location"
	ProposalHook        ProposalKind = "propose_hook"
	ProposalEncounter   ProposalKind = "propose_encounter"
	ProposalClue        ProposalKind = "propose_clue"
	ProposalComplication ProposalKind = "propose_complication"
	ProposalObject      ProposalKind = "propose_object"
)

type ProceduralProposal struct {
	Kind        ProposalKind      `json:"kind"`
	Summary     string            `json:"summary"`
	Rationale   string            `json:"rationale"`
	NewScene    *ModuleScene      `json:"newScene,omitempty"`
	NewEntities []ModuleEntity    `json:"newEntities,omitempty"`
	NewObjects  []ModuleObject    `json:"newObjects,omitempty"`
	NewClues    []ModuleClue      `json:"newClues,omitempty"`
	NewHooks    []string          `json:"newHooks,omitempty"`
	StateEvents []StateEvent      `json:"stateEvents,omitempty"`
	RiskFlags   []string          `json:"riskFlags,omitempty"`
}

type CanonizationRequest struct {
	CampaignID  string `json:"campaignId"`
	SceneID     string `json:"sceneId"`
	Detail      string `json:"detail"`
	PlayerEngagement int `json:"playerEngagement"`
}

type CanonizationDecision struct {
	Canonize  bool   `json:"canonize"`
	Reason    string `json:"reason"`
	EntityID  string `json:"entityId,omitempty"`
	ObjectID  string `json:"objectId,omitempty"`
	ClueID    string `json:"clueId,omitempty"`
}

type InterestSignal struct {
	ID         string `json:"id"`
	CampaignID string `json:"campaignId"`
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Strength   int    `json:"strength"`
	Reason     string `json:"reason"`
}

type PrepCard struct {
	ID         string `json:"id"`
	CampaignID string `json:"campaignId"`
	Title      string `json:"title"`
	UseWhen    string `json:"useWhen"`
	Summary    string `json:"summary"`
	ConnectsTo []string `json:"connectsTo"`
}
