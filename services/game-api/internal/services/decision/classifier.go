package decision

import (
	"context"
	"slices"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// Classifier matches intent.Parser.Classify, the constrained LLM classifier.
type Classifier interface {
	Classify(ctx context.Context, sceneSummary, entityList, objectList, characterSummary, say, do, inputMode string) (*domain.IntentResult, error)
}

// ClassifierDecider is the outage fallback: one LLM classification mapped
// into the same TurnDecision shape Jev produces.
type ClassifierDecider struct {
	Classifier Classifier
}

func (c *ClassifierDecider) Decide(ctx context.Context, in TurnInput, gate Gate) (*TurnDecision, []Exchange, error) {
	mode := "act"
	if in.Do == "" && in.Say != "" {
		mode = "say"
	}
	r, err := c.Classifier.Classify(ctx, in.SceneSummary, in.EntityList, in.ObjectList, in.CharacterSummary, in.Say, in.Do, mode)
	if err != nil {
		return nil, nil, err
	}
	return FromIntentResult(r, in), nil, nil
}

// FromIntentResult maps the legacy constrained vocabulary onto a TurnDecision.
// The classifier's single confidence is applied to every answer.
func FromIntentResult(r *domain.IntentResult, in TurnInput) *TurnDecision {
	conf := r.Confidence
	yes := Flag{Yes: true, P: conf, Confidence: conf, Asked: true}
	no := Flag{Yes: false, P: 1 - conf, Confidence: conf, Asked: true}

	main, attackMode, moving, talking, looking := mapAction(r)
	ts := TurnStructure{
		Main:      Pick{Value: main, Confidence: conf, Asked: true},
		Bonus:     Pick{Value: ActNone, Confidence: conf, Asked: true},
		Moving:    no,
		Talking:   no,
		Looking:   no,
		Recalling: no,
	}
	if moving {
		ts.Moving = yes
	}
	if talking || (in.Say != "" && main != ActInfluence) {
		ts.Talking = yes
	}
	if looking {
		ts.Looking = yes
	}

	steps := PlannedSteps(ts)
	for i := range steps {
		st := &steps[i]
		if st.Step == StepMove {
			st.Target = Pick{Value: matchDestination(in.Scene, r.Targets), Confidence: conf, Asked: true}
			continue
		}
		st.Target = Pick{Value: firstTarget(r.Targets), Confidence: conf, Asked: true}
		if st.Step == StepMain && main == ActAttack {
			st.AttackMode = Pick{Value: attackMode, Confidence: conf, Asked: true}
			st.Advantage = Pick{Value: "normal", Confidence: conf, Asked: true}
		}
		if rollable(st.Step, st.Action) {
			st.Advantage = Pick{Value: "normal", Confidence: conf, Asked: true}
			st.NeedsRoll = no
			if pc := r.ProposedCheck; pc != nil {
				st.NeedsRoll = yes
				st.Difficulty = Level{Value: levelFromCheck(pc), Confidence: conf, Asked: true}
				st.Difficulty.Raw = float64(st.Difficulty.Value)
				if s := pc.Skill; s != "" && slices.Contains(AllowedSkills(st.Step, st.Action), s) {
					st.Skill = Pick{Value: s, Confidence: conf, Asked: true}
				} else if skills := AllowedSkills(st.Step, st.Action); len(skills) > 0 {
					st.Skill = Pick{Value: skills[0], Confidence: conf * 0.5, Asked: true}
				}
			}
		}
	}
	return &TurnDecision{Source: "classifier", Structure: ts, Steps: steps}
}

func mapAction(r *domain.IntentResult) (main, attackMode string, moving, talking, looking bool) {
	attackMode = "weapon"
	if r.DNDAction != nil {
		switch *r.DNDAction {
		case domain.DNDActionAttack:
			return ActAttack, attackMode, false, false, false
		case domain.DNDActionGrapple:
			return ActAttack, "grapple", false, false, false
		case domain.DNDActionShove:
			return ActAttack, "shove", false, false, false
		case domain.DNDActionCastSpell:
			return ActMagic, attackMode, false, false, false
		case domain.DNDActionDash:
			return ActDash, attackMode, true, false, false
		case domain.DNDActionDisengage:
			return ActDisengage, attackMode, true, false, false
		case domain.DNDActionDodge:
			return ActDodge, attackMode, false, false, false
		case domain.DNDActionHelp:
			return ActHelp, attackMode, false, false, false
		case domain.DNDActionHide:
			return ActHide, attackMode, false, false, false
		case domain.DNDActionReady:
			return ActReady, attackMode, false, false, false
		case domain.DNDActionSearch:
			return ActSearch, attackMode, false, false, false
		case domain.DNDActionUseObject, domain.DNDActionImprovise:
			return ActUtilize, attackMode, false, false, false
		}
	}
	switch r.BasicAction {
	case domain.BasicActionAttack:
		return ActAttack, attackMode, false, false, false
	case domain.BasicActionTalk:
		if r.ProposedCheck != nil {
			return ActInfluence, attackMode, false, true, false
		}
		return ActNone, attackMode, false, true, false
	case domain.BasicActionMove, domain.BasicActionTravel:
		return ActNone, attackMode, true, false, false
	case domain.BasicActionInspect:
		return ActNone, attackMode, false, false, true
	case domain.BasicActionSearch:
		return ActSearch, attackMode, false, false, false
	case domain.BasicActionUseObject:
		return ActUtilize, attackMode, false, false, false
	case domain.BasicActionDefend:
		return ActDodge, attackMode, false, false, false
	case domain.BasicActionHide, domain.BasicActionSneak:
		return ActHide, attackMode, false, false, false
	case domain.BasicActionCast:
		return ActMagic, attackMode, false, false, false
	case domain.BasicActionHelp:
		return ActHelp, attackMode, false, false, false
	}
	return ActNone, attackMode, false, false, false
}

func firstTarget(ts []domain.IntentTarget) string {
	for _, t := range ts {
		if t.EntityID != "" {
			return t.EntityID
		}
		if t.ObjectID != "" {
			return t.ObjectID
		}
	}
	return OptNone
}

func matchDestination(scene *domain.Scene, ts []domain.IntentTarget) string {
	if scene == nil {
		return OptUnclear
	}
	for _, t := range ts {
		name := strings.ToLower(t.Name)
		if name == "" {
			continue
		}
		for _, x := range scene.Exits {
			if strings.Contains(name, strings.ToLower(x.Direction)) || strings.Contains(strings.ToLower(x.Description), name) {
				return ExitPrefix + x.Direction
			}
		}
		for _, z := range scene.Zones {
			if strings.EqualFold(z.Name, t.Name) || z.ID == t.ObjectID {
				return ZonePrefix + z.ID
			}
		}
	}
	return OptUnclear
}

func levelFromCheck(pc *domain.ProposedCheck) int {
	if pc.DC > 0 {
		return max(0, min(5, (pc.DC+2)/5-1))
	}
	switch pc.Difficulty {
	case "easy":
		return 1
	case "hard":
		return 3
	case "very_hard":
		return 4
	}
	return 2
}
