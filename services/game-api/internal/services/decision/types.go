package decision

import (
	"context"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// Main actions, 2024 5e rules, in canonical order. "none" is last because Jev
// leans toward earlier options and "no action" should never win by position.
const (
	ActAttack    = "attack"
	ActDash      = "dash"
	ActDisengage = "disengage"
	ActDodge     = "dodge"
	ActHelp      = "help"
	ActHide      = "hide"
	ActInfluence = "influence"
	ActMagic     = "magic"
	ActReady     = "ready"
	ActSearch    = "search"
	ActStudy     = "study"
	ActUtilize   = "utilize"
	ActNone      = "none"

	BonusOffhandAttack = "offhand_attack"
)

// Step names: also the prefix of pass-2 question keys ("main.target").
type StepName string

const (
	StepMove   StepName = "move"
	StepMain   StepName = "main"
	StepBonus  StepName = "bonus"
	StepLook   StepName = "look"
	StepRecall StepName = "recall"
	StepTalk   StepName = "talk"
)

// Special option names used in dynamic lists.
const (
	OptNone        = "none"
	OptUnclear     = "unclear"
	OptNewPosition = "new_position"
	OptStay        = "stay"
	ExitPrefix     = "exit:"
	ZonePrefix     = "zone:"
)

// Pick is the result of a Choice question.
type Pick struct {
	Value      string             `json:"value"`
	Confidence float64            `json:"confidence"`
	RunnerUp   string             `json:"runnerUp,omitempty"`
	Probs      map[string]float64 `json:"probs,omitempty"`
	Asked      bool               `json:"asked"`
}

// Flag is the result of a Noul question.
type Flag struct {
	Yes        bool    `json:"yes"`
	P          float64 `json:"p"`
	Confidence float64 `json:"confidence"`
	Asked      bool    `json:"asked"`
}

// Level is the result of a Score question, rounded to an integer level.
type Level struct {
	Value      int     `json:"value"`
	Raw        float64 `json:"raw"`
	Confidence float64 `json:"confidence"`
	Asked      bool    `json:"asked"`
}

// TurnStructure is the pass-1 answer: what the player is doing this turn.
type TurnStructure struct {
	Main      Pick `json:"main"`
	Bonus     Pick `json:"bonus"`
	Moving    Flag `json:"moving"`
	Talking   Flag `json:"talking"`
	Looking   Flag `json:"looking"`
	Recalling Flag `json:"recalling"`
	// ClarifyQuestion is set when the decider itself wants to ask the player
	// (the LLM classifier can; Jev signals doubt through confidence).
	ClarifyQuestion string `json:"clarifyQuestion,omitempty"`
}

// StepDetail is the pass-2 answer for one step of the turn. Unasked fields
// have Asked == false.
type StepDetail struct {
	Step       StepName `json:"step"`
	Action     string   `json:"action"`
	Target     Pick     `json:"target"`
	Skill      Pick     `json:"skill"`
	AttackMode Pick     `json:"attackMode"`
	NeedsRoll  Flag     `json:"needsRoll"`
	Difficulty Level    `json:"difficulty"`
	Advantage  Pick     `json:"advantage"`
	Elevated   Flag     `json:"elevated"`
	Cover      Flag     `json:"cover"`
}

// TurnDecision is everything the decision model concluded about a turn.
type TurnDecision struct {
	Source    string        `json:"source"` // "jev" or "classifier"
	Model     string        `json:"model"`
	Structure TurnStructure `json:"structure"`
	Steps     []StepDetail  `json:"steps"`
	// Partial is true when the gate stopped after pass 1.
	Partial bool `json:"partial"`
}

// TurnInput is the context a decision is made from.
type TurnInput struct {
	Scene     *domain.Scene
	Character *domain.PlayerCharacter

	// Pre-rendered context from turn.TurnContext.
	SceneSummary     string
	EntityList       string
	ObjectList       string
	CharacterSummary string
	RecentHistory    string

	Say string
	Do  string
}

// Gate is consulted after pass 1. Returning false stops before pass 2
// (e.g. pass 1 needs clarification, so pass-2 questions would be moot).
type Gate func(TurnStructure) bool

// Decider produces a TurnDecision. Exchanges holds the raw Jev traffic (nil
// for non-Jev deciders) so the caller can persist it to the event log.
type Decider interface {
	Decide(ctx context.Context, in TurnInput, gate Gate) (*TurnDecision, []Exchange, error)
}

// InCombat reports whether the action economy applies: the scene is flagged
// as combat, or a visible, living hostile the player knows about is present.
// An unnoticed one must not give itself away here.
func InCombat(scene *domain.Scene) bool {
	if scene == nil {
		return false
	}
	if scene.InCombat {
		return true
	}
	for _, e := range scene.Entities {
		if e.Visible && e.KnownToPlayer && e.Disposition == domain.DispositionHostile {
			return true
		}
	}
	return false
}
