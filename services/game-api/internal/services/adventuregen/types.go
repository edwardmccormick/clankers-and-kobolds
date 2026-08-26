package adventuregen

import "github.com/tedmccormick/referee-loop/services/game-api/internal/domain"

type PlannerOutput struct {
	Slug       string                `json:"slug"`
	Campaign   domain.ModuleCampaign `json:"campaign"`
	Characters []CharacterBrief      `json:"characters"`
	Scenes     []SceneBrief          `json:"scenes"`
	Batches    []SceneBatch          `json:"batches"`
}

type CharacterBrief struct {
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Ancestry      string `json:"ancestry"`
	ClassName     string `json:"className"`
	Level         int    `json:"level"`
	Role          string `json:"role"`
	StartingScene string `json:"startingScene"`
}

type SceneBrief struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Complexity  string   `json:"complexity"`
	ZoneCount   int      `json:"zoneCount"`
	EntityCount int      `json:"entityCount"`
	Connections []string `json:"connections"`
}

type SceneBatch struct {
	SceneSlugs   []string `json:"sceneSlugs"`
	UseElaborate bool     `json:"useElaborate"`
}

type BuilderOutput struct {
	Scenes     []domain.ModuleScene       `json:"scenes"`
	Characters []domain.CharacterTemplate `json:"characters,omitempty"`
}

type ProgressEvent struct {
	Stage      string `json:"stage"`
	Message    string `json:"message"`
	Progress   int    `json:"progress"`
	BatchIdx   int    `json:"batchIdx,omitempty"`
	BatchTotal int    `json:"batchTotal,omitempty"`
}
