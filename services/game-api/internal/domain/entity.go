package domain

type Entity struct {
	ID            string       `json:"id"`
	SceneID       string       `json:"sceneId"`
	Name          string       `json:"name"`
	Kind          EntityKind   `json:"kind"`
	Description   string       `json:"description"`
	Disposition   Disposition  `json:"disposition"`
	CurrentZoneID string       `json:"currentZoneId"`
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

type EntityKind string

const (
	EntityPC       EntityKind = "pc"
	EntityAlly     EntityKind = "ally"
	EntityNPC      EntityKind = "npc"
	EntityEnemy    EntityKind = "enemy"
	EntityCreature EntityKind = "creature"
)

type Disposition string

const (
	DispositionFriendly   Disposition = "friendly"
	DispositionNeutral    Disposition = "neutral"
	DispositionHostile    Disposition = "hostile"
	DispositionAfraid     Disposition = "afraid"
	DispositionSuspicious Disposition = "suspicious"
	DispositionUnknown    Disposition = "unknown"
	DispositionLoyal      Disposition = "loyal"
	DispositionDead       Disposition = "dead"
)

type MinimalStats struct {
	AC            int    `json:"ac"`
	AttackBonus   int    `json:"attackBonus"`
	DamageFormula string `json:"damageFormula"`
}

type EnemyTactic struct {
	Priority       []string `json:"priority"`
	Morale         int      `json:"morale"`
	PreferredRange string   `json:"preferredRange"`
	Behavior       string   `json:"behavior"`
}
