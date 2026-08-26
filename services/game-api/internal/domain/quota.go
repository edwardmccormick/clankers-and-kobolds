package domain

import "time"

type PlanName string

const (
	PlanFree         PlanName = "free"
	PlanAdventurer   PlanName = "adventurer"
	PlanWorldbuilder PlanName = "worldbuilder"
	PlanTinkerer     PlanName = "tinkerer"
)

type PlanLimits struct {
	AdventureActionsDay   int  `json:"adventureActionsDay"`
	DMInquiriesDay        int  `json:"dmInquiriesDay"`
	BuilderCreditsMonth   int  `json:"builderCreditsMonth"`
	ImageCreditsMonth     int  `json:"imageCreditsMonth"`
	ProceduralBranchesDay int  `json:"proceduralBranchesDay"`
	RichNarration         bool `json:"richNarration"`
	BYOKeysEnabled        bool `json:"byoKeysEnabled"`
}

var DefaultPlanLimits = map[PlanName]PlanLimits{
	PlanFree: {
		AdventureActionsDay:   25,
		DMInquiriesDay:        50,
		BuilderCreditsMonth:   0,
		ImageCreditsMonth:     0,
		ProceduralBranchesDay: 0,
		RichNarration:         false,
		BYOKeysEnabled:        false,
	},
	PlanAdventurer: {
		AdventureActionsDay:   100,
		DMInquiriesDay:        200,
		BuilderCreditsMonth:   5,
		ImageCreditsMonth:     20,
		ProceduralBranchesDay: 3,
		RichNarration:         true,
		BYOKeysEnabled:        false,
	},
	PlanWorldbuilder: {
		AdventureActionsDay:   250,
		DMInquiriesDay:        500,
		BuilderCreditsMonth:   50,
		ImageCreditsMonth:     100,
		ProceduralBranchesDay: 10,
		RichNarration:         true,
		BYOKeysEnabled:        false,
	},
	PlanTinkerer: {
		AdventureActionsDay:   500,
		DMInquiriesDay:        1000,
		BuilderCreditsMonth:   200,
		ImageCreditsMonth:     200,
		ProceduralBranchesDay: 50,
		RichNarration:         true,
		BYOKeysEnabled:        true,
	},
}

func GetPlanLimits(plan string) PlanLimits {
	if limits, ok := DefaultPlanLimits[PlanName(plan)]; ok {
		return limits
	}
	return DefaultPlanLimits[PlanFree]
}

type UsageEventType string

const (
	UsageAdventureAction UsageEventType = "adventure_action"
	UsageDMInquiry       UsageEventType = "dm_inquiry"
	UsageBuilderCredit   UsageEventType = "builder_credit"
	UsageImageCredit     UsageEventType = "image_credit"
	UsageProceduralBranch UsageEventType = "procedural_branch"
)

type UsageEvent struct {
	ID         string         `json:"id"`
	UserID     string         `json:"userId"`
	CampaignID string         `json:"campaignId"`
	EventType  UsageEventType `json:"eventType"`
	Quantity   int            `json:"quantity"`
	CostClass  string         `json:"costClass"`
	CostUSD    float64        `json:"costUsd"`
	CreatedAt  time.Time      `json:"createdAt"`
}

type DailySummary struct {
	UserID              string         `json:"userId"`
	Plan                PlanName       `json:"plan"`
	Limits              PlanLimits     `json:"limits"`
	AdventureActionsUsed int           `json:"adventureActionsUsed"`
	DMInquiriesUsed     int            `json:"dmInquiriesUsed"`
	BuilderCreditsUsed  int            `json:"builderCreditsUsed"`
	Counts              map[UsageEventType]int `json:"counts"`
}
