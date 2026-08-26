package domain

type Module struct {
	Schema             string              `json:"$schema"`
	Slug               string              `json:"slug"`
	Campaign           ModuleCampaign      `json:"campaign"`
	CharacterTemplates []CharacterTemplate `json:"characterTemplates"`
	Scenes             []ModuleScene       `json:"scenes"`
	ExpansionSeeds     []ModuleSeed        `json:"expansionSeeds,omitempty"`
	Clues              []ModuleClue        `json:"clues,omitempty"`
}

type ModuleCampaign struct {
	Title       string          `json:"title"`
	Preamble    string          `json:"preamble,omitempty"`
	Genre       CampaignGenre   `json:"genre"`
	Ruleset     Ruleset         `json:"ruleset"`
	Strictness  RulesStrictness `json:"strictness"`
	Tone        CampaignTone    `json:"tone"`
	TableConfig TableConfig     `json:"tableConfig"`
}

type CharacterTemplate struct {
	Slug          string         `json:"slug"`
	Name          string         `json:"name"`
	Backstory     string         `json:"backstory,omitempty"`
	Ancestry      string         `json:"ancestry"`
	ClassName     string         `json:"className"`
	Level         int            `json:"level"`
	HP            HitPoints      `json:"hp"`
	ArmorClass    int            `json:"armorClass"`
	Attributes    Attributes     `json:"attributes"`
	Skills        map[string]int `json:"skills"`
	Equipment     []EquipmentItem `json:"equipment"`
	StartingScene string         `json:"startingScene"`
	StartingZone  string         `json:"startingZone"`
}

type ModuleScene struct {
	Slug         string             `json:"slug"`
	Title        string             `json:"title"`
	Summary      string             `json:"summary"`
	Sensory      SensoryDescription `json:"sensory"`
	Exits        []ModuleExit       `json:"exits"`
	Clocks       []ModuleClock      `json:"clocks"`
	HiddenFacts  []ModuleHiddenFact `json:"hiddenFacts"`
	VisibleFacts []string           `json:"visibleFacts"`
	Zones        []ModuleZone       `json:"zones"`
	Entities     []ModuleEntity     `json:"entities"`
	Objects      []ModuleObject     `json:"objects"`
}

type ModuleExit struct {
	Direction   string `json:"direction"`
	TargetScene string `json:"targetScene"`
	Description string `json:"description"`
	Locked      bool   `json:"locked"`
}

type ModuleClock struct {
	Slug               string `json:"slug"`
	Name               string `json:"name"`
	Current            int    `json:"current"`
	Max                int    `json:"max"`
	Visible            bool   `json:"visible"`
	TriggerDescription string `json:"triggerDescription"`
}

type ModuleHiddenFact struct {
	Slug            string `json:"slug"`
	Content         string `json:"content"`
	RevealCondition string `json:"revealCondition"`
	Revealed        bool   `json:"revealed"`
}

type ModuleZone struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	AdjacentZones []string `json:"adjacentZones"`
	Tags          []string `json:"tags"`
}

type ModuleEntity struct {
	Slug          string       `json:"slug"`
	Name          string       `json:"name"`
	Kind          EntityKind   `json:"kind"`
	Description   string       `json:"description"`
	Disposition   Disposition  `json:"disposition"`
	Zone          string       `json:"zone"`
	Stats         *MinimalStats `json:"stats,omitempty"`
	HP            *HitPoints   `json:"hp,omitempty"`
	Visible       bool         `json:"visible"`
	KnownToPlayer bool         `json:"knownToPlayer"`
	DialogueStyle string       `json:"dialogueStyle,omitempty"`
	Goals         []string     `json:"goals,omitempty"`
	Secrets       []string     `json:"secrets,omitempty"`
	Conditions    []Condition  `json:"conditions"`
	Tactics       *EnemyTactic `json:"tactics,omitempty"`
}

type ModuleObject struct {
	Slug         string                  `json:"slug"`
	Name         string                  `json:"name"`
	Description  string                  `json:"description"`
	Zone         string                  `json:"zone"`
	Tags         []string                `json:"tags"`
	State        map[string]any          `json:"state"`
	Interactions []InteractionDefinition `json:"interactions"`
}

type ModuleSeed struct {
	Slug        string            `json:"slug"`
	Kind        string            `json:"kind"`
	Trigger     string            `json:"trigger"`
	ConnectsTo  map[string]string `json:"connectsTo,omitempty"`
	Tone        string            `json:"tone,omitempty"`
	Constraints []string          `json:"constraints,omitempty"`
}

type ModuleClue struct {
	Slug           string   `json:"slug"`
	Scene          string   `json:"scene,omitempty"`
	Description    string   `json:"description"`
	RevealsFactID  string   `json:"revealsFactId,omitempty"`
	Importance     string   `json:"importance"`
	DiscoveryMode  string   `json:"discoveryMode"`
	PrimaryMethod  string   `json:"primaryMethod,omitempty"`
	BackupMethods  []string `json:"backupMethods,omitempty"`
	FailureOutcome string   `json:"failureOutcome,omitempty"`
}
