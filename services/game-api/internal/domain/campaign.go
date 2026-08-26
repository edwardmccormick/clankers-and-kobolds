package domain

import "time"

type Campaign struct {
	ID          string          `json:"id"`
	UserID      string          `json:"userId,omitempty"`
	Title       string          `json:"title"`
	Preamble    string          `json:"preamble,omitempty"`
	Genre       CampaignGenre   `json:"genre"`
	Ruleset     Ruleset         `json:"ruleset"`
	Strictness  RulesStrictness `json:"strictness"`
	Tone        CampaignTone    `json:"tone"`
	TableConfig TableConfig     `json:"tableConfig"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type CampaignGenre string

const (
	GenreFantasy   CampaignGenre = "fantasy"
	GenreSciFi     CampaignGenre = "sci_fi"
	GenreSuperhero CampaignGenre = "superhero"
	GenreHorror    CampaignGenre = "horror"
	GenreCustom    CampaignGenre = "custom"
)

type Ruleset string

const (
	RulesetMVPFantasy Ruleset = "mvp_fantasy"
	RulesetDND5ESRD   Ruleset = "dnd5e_srd"
	RulesetCustom     Ruleset = "custom"
)

type RulesStrictness string

const (
	StrictnessCinematic RulesStrictness = "cinematic"
	StrictnessBalanced  RulesStrictness = "balanced"
	StrictnessStrict    RulesStrictness = "strict"
)

type CampaignTone struct {
	Grit      int `json:"grit"`
	Humor     int `json:"humor"`
	Lethality int `json:"lethality"`
	Heroism   int `json:"heroism"`
}

type TableConfig struct {
	Violence    string `json:"violence"`    // mild, standard, brutal
	PuzzleDiff  string `json:"puzzleDiff"`  // low, medium, high
	FailureStyle string `json:"failureStyle"` // gentle, consequential, lethal
	NPCVerbosity string `json:"npcVerbosity"` // short, natural, theatrical
}
