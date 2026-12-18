package decision

import (
	"context"
	"slices"
	"strings"
	"unicode"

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
	d := FromIntentResult(r, in)
	if gate != nil && !gate(d.Structure) {
		d.Partial, d.Steps = true, nil
	}
	return d, nil, nil
}

// FromIntentResult maps the legacy constrained vocabulary onto a TurnDecision.
// The classifier's single confidence is applied to every answer.
func FromIntentResult(r *domain.IntentResult, in TurnInput) *TurnDecision {
	conf := r.Confidence
	if r.RequiresClarify {
		conf = 0 // asks even if the classifier supplied no question
	}
	yes := Flag{Yes: true, P: conf, Confidence: conf, Asked: true}
	no := Flag{Yes: false, P: 1 - conf, Confidence: conf, Asked: true}

	main, attackMode, moving, talking, looking := mapAction(r)
	ts := TurnStructure{
		Main:      Pick{Value: main, Confidence: conf, Asked: true},
		Bonus:     Pick{Value: ActNone}, // the classifier has no bonus actions
		Moving:    no,
		Talking:   no,
		Looking:   no,
		Recalling: no,
	}
	if r.RequiresClarify {
		ts.ClarifyQuestion = strings.TrimSpace(r.ClarifyQuestion)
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
			dest := matchDestination(in.Scene, r.Targets)
			if dest == OptUnclear && (main == ActDash || main == ActDisengage) && !namesPlace(r.Targets) {
				dest = OptStay // "I disengage" is complete without a destination
			}
			st.Target = Pick{Value: dest, Confidence: conf, Asked: true}
			continue
		}
		if k, ok := targetsFor(st.Step, st.Action); ok {
			st.Target = Pick{Value: firstTarget(TargetOptions(in.Scene, k), r.Targets), Confidence: conf, Asked: true}
		}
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

// firstTarget returns the first classifier target that is a valid option. IDs
// come from an LLM, so one that isn't on the list makes the target unclear.
func firstTarget(valid Options, ts []domain.IntentTarget) string {
	result := OptNone
	for _, t := range ts {
		for _, id := range []string{t.EntityID, t.ObjectID} {
			if id == "" {
				continue
			}
			if slices.ContainsFunc(valid, func(o Option) bool { return o.Name == id }) {
				return id
			}
			result = OptUnclear
		}
	}
	return result
}

// namesPlace reports whether a target is something other than a creature.
func namesPlace(ts []domain.IntentTarget) bool {
	return slices.ContainsFunc(ts, func(t domain.IntentTarget) bool { return t.EntityID == "" && (t.Name != "" || t.ObjectID != "") })
}

// containsWords reports whether phrase appears in s as a run of whole words.
func containsWords(s, phrase string) bool {
	words := func(s string) string {
		return " " + strings.Join(strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ") + " "
	}
	p := words(phrase)
	return strings.TrimSpace(p) != "" && strings.Contains(words(s), p)
}

// matchDestination finds where the player is going, strongest match first. A
// spot in the room beats an exit that merely mentions it ("stairs behind the
// altar"), since taking an exit by mistake leaves the scene.
func matchDestination(scene *domain.Scene, ts []domain.IntentTarget) string {
	if scene == nil {
		return OptUnclear
	}
	zone := func(match func(z domain.SceneZone, t domain.IntentTarget) bool) string {
		for _, t := range ts {
			for _, z := range scene.Zones {
				if match(z, t) {
					return ZonePrefix + z.ID
				}
			}
		}
		return ""
	}
	exit := func(match func(x domain.SceneExit, name string) bool) string {
		for _, t := range ts {
			for _, x := range scene.Exits {
				if t.Name != "" && match(x, strings.ToLower(t.Name)) {
					return ExitPrefix + x.Direction
				}
			}
		}
		return ""
	}
	dest := zone(func(z domain.SceneZone, t domain.IntentTarget) bool {
		return z.ID == t.ObjectID || (t.Name != "" && strings.EqualFold(z.Name, t.Name))
	})
	if dest == "" {
		dest = exit(func(x domain.SceneExit, name string) bool {
			return containsWords(name, strings.ToLower(x.Direction))
		})
	}
	if dest == "" {
		dest = zone(func(z domain.SceneZone, t domain.IntentTarget) bool {
			zn, name := strings.ToLower(z.Name), strings.ToLower(t.Name)
			return zn != "" && name != "" && (strings.Contains(zn, name) || strings.Contains(name, zn))
		})
	}
	if dest == "" {
		dest = exit(func(x domain.SceneExit, name string) bool {
			return strings.Contains(strings.ToLower(x.Description), name)
		})
	}
	if dest == "" {
		return OptUnclear
	}
	return dest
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
