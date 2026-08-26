package domain

type Scene struct {
	ID                 string             `json:"id"`
	CampaignID         string             `json:"campaignId"`
	Title              string             `json:"title"`
	Summary            string             `json:"summary"`
	SensoryDescription SensoryDescription `json:"sensoryDescription"`
	Zones              []SceneZone        `json:"zones"`
	Entities           []Entity           `json:"entities"`
	Objects            []SceneObject      `json:"objects"`
	Exits              []SceneExit        `json:"exits"`
	Clocks             []Clock            `json:"clocks"`
	HiddenFacts        []HiddenFact       `json:"hiddenFacts"`
	VisibleFacts       []string           `json:"visibleFacts"`
	InCombat           bool               `json:"inCombat"`
}

type SensoryDescription struct {
	Sight      []string `json:"sight"`
	Sound      []string `json:"sound"`
	Smell      []string `json:"smell"`
	Atmosphere []string `json:"atmosphere"`
}

type SceneZone struct {
	ID              string   `json:"id"`
	SceneID         string   `json:"sceneId"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	AdjacentZoneIDs []string `json:"adjacentZoneIds"`
	Tags            []string `json:"tags"`
}

type SceneExit struct {
	Direction     string `json:"direction"`
	TargetSceneID string `json:"targetSceneId"`
	Description   string `json:"description"`
	Locked        bool   `json:"locked"`
}

type SceneObject struct {
	ID            string                  `json:"id"`
	SceneID       string                  `json:"sceneId"`
	Name          string                  `json:"name"`
	Description   string                  `json:"description"`
	CurrentZoneID string                  `json:"currentZoneId"`
	Tags          []string                `json:"tags"`
	State         map[string]any          `json:"state"`
	Interactions  []InteractionDefinition `json:"interactions"`
}

type InteractionDefinition struct {
	Verb         string `json:"verb"`
	Precondition string `json:"precondition,omitempty"`
	Outcome      string `json:"outcome"`
}

type Clock struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Current     int    `json:"current"`
	Max         int    `json:"max"`
	Visible     bool   `json:"visible"`
	TriggerDesc string `json:"triggerDescription"`
}

type HiddenFact struct {
	ID              string `json:"id"`
	Content         string `json:"content"`
	RevealCondition string `json:"revealCondition"`
	Revealed        bool   `json:"revealed"`
}
