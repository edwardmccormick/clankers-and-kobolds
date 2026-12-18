package adjudicate

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	d "github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
)

// Clarification asks the player what they meant instead of resolving.
type Clarification struct {
	// Question is the template question. When UseLLM is set it is the
	// fallback if the narrator can't produce a better one.
	Question string
	UseLLM   bool
	Reasons  []string
}

// Policy holds confidence thresholds for questions about player intent.
// Only intent questions (action, target, destination, attack mode) can ask
// the player; skill, roll, difficulty and advantage are DM judgments and
// always take Jev's top answer.
type Policy struct {
	Thresholds map[string]float64 `yaml:"thresholds"`
}

const defaultThreshold = 0.5

func DefaultPolicy() Policy {
	return Policy{Thresholds: map[string]float64{
		"main_action":  0.6,
		"bonus_action": 0.5,
		"target":       0.5,
		"destination":  0.5,
		"attack_mode":  0.5,
	}}
}

func (p Policy) Threshold(field string) float64 {
	if v, ok := p.Thresholds[field]; ok {
		return v
	}
	return defaultThreshold
}

// ParsePolicy reads YAML thresholds over the defaults.
func ParsePolicy(data []byte) (Policy, error) {
	pol := DefaultPolicy()
	var file Policy
	if err := yaml.Unmarshal(data, &file); err != nil {
		return pol, err
	}
	maps.Copy(pol.Thresholds, file.Thresholds)
	return pol, nil
}

// LoadPolicy reads a policy file; a missing file yields the defaults.
func LoadPolicy(path string) (Policy, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return DefaultPolicy(), nil
	}
	if err != nil {
		return DefaultPolicy(), err
	}
	return ParsePolicy(data)
}

type doubt struct {
	field    string
	question string
}

// AfterPass1 checks the turn structure. Nil means proceed to pass 2.
func (p Policy) AfterPass1(ts d.TurnStructure, scene *domain.Scene) *Clarification {
	if ts.ClarifyQuestion != "" {
		return &Clarification{Question: ts.ClarifyQuestion, Reasons: []string{"the classifier asked for clarification"}}
	}
	var doubts []doubt
	main := ts.Main
	inCombat := InCombat(scene)
	if !inCombat && slices.Contains(movementFlavored, main.Value) {
		// Outside combat there's no action economy: dash, disengage and
		// dodge are just moving, so their probability mass pools.
		pooled := 0.0
		for _, a := range movementFlavored {
			pooled += main.Probs[a]
		}
		main.Confidence = max(main.Confidence, pooled)
	}
	phrase := actionPhrase
	if ts.Moving.Yes {
		phrase = func(v string) string {
			if v == d.ActNone {
				return "to just move"
			}
			return actionPhrase(v)
		}
	}
	if dt := p.check("main_action", main, phrase, scene); dt != nil {
		doubts = append(doubts, *dt)
	}
	if dt := p.check("bonus_action", ts.Bonus, actionPhrase, scene); dt != nil {
		doubts = append(doubts, *dt)
	}
	return decide(doubts, nil)
}

// AfterPass2 checks per-step intent answers and contradictions.
func (p Policy) AfterPass2(dec *d.TurnDecision, scene *domain.Scene) *Clarification {
	if dec == nil {
		return nil
	}
	var doubts []doubt
	var hard []string
	for _, st := range dec.Steps {
		field := "target"
		if st.Step == d.StepMove {
			field = "destination"
		}
		if st.Target.Asked && st.Target.Value == d.OptUnclear {
			hard = append(hard, fmt.Sprintf("%s %s is unclear", st.Step, field))
		} else if dt := p.check(field, st.Target, func(v string) string { return targetPhrase(v, scene) }, scene); dt != nil {
			doubts = append(doubts, *dt)
		}
		if dt := p.check("attack_mode", st.AttackMode, attackModePhrase, scene); dt != nil {
			doubts = append(doubts, *dt)
		}
		if needsTarget(st) && st.Target.Asked && st.Target.Value == d.OptNone {
			hard = append(hard, fmt.Sprintf("%s %s has no target", st.Step, st.Action))
		}
	}
	return decide(doubts, hard)
}

func needsTarget(st d.StepDetail) bool {
	switch st.Action {
	case d.ActAttack, d.BonusOffhandAttack, d.ActInfluence:
		return true
	}
	return false
}

func (p Policy) check(field string, pk d.Pick, phrase func(string) string, _ *domain.Scene) *doubt {
	if !pk.Asked || pk.Confidence >= p.Threshold(field) {
		return nil
	}
	q := fmt.Sprintf("Did you mean %s?", phrase(pk.Value))
	if pk.RunnerUp != "" {
		q = fmt.Sprintf("Did you mean %s, or %s?", phrase(pk.Value), phrase(pk.RunnerUp))
	}
	return &doubt{field: fmt.Sprintf("%s=%s (%.2f)", field, pk.Value, pk.Confidence), question: q}
}

// decide: one soft doubt → template; two or more, or any hard problem → LLM.
func decide(doubts []doubt, hard []string) *Clarification {
	if len(doubts) == 0 && len(hard) == 0 {
		return nil
	}
	c := &Clarification{}
	for _, dt := range doubts {
		c.Reasons = append(c.Reasons, "low confidence: "+dt.field)
	}
	c.Reasons = append(c.Reasons, hard...)
	if len(doubts) == 1 && len(hard) == 0 {
		c.Question = doubts[0].question
		return c
	}
	c.UseLLM = true
	c.Question = "What exactly are you trying to do?"
	if len(doubts) > 0 {
		c.Question = doubts[0].question
	}
	return c
}

// movementFlavored main actions differ only under the action economy.
var movementFlavored = []string{d.ActNone, d.ActDash, d.ActDisengage, d.ActDodge}

var actionPhrases = map[string]string{
	d.ActAttack:          "to attack",
	d.ActDash:            "to dash",
	d.ActDisengage:       "to disengage",
	d.ActDodge:           "to dodge",
	d.ActHelp:            "to help",
	d.ActHide:            "to hide",
	d.ActInfluence:       "to try to influence someone",
	d.ActMagic:           "to use magic",
	d.ActReady:           "to ready an action",
	d.ActSearch:          "to search",
	d.ActStudy:           "to study it",
	d.ActUtilize:         "to use something",
	d.ActNone:            "to do nothing in particular",
	d.BonusOffhandAttack: "to make an off-hand attack",
}

func actionPhrase(v string) string {
	if p, ok := actionPhrases[v]; ok {
		return p
	}
	return "to " + strings.ReplaceAll(v, "_", " ")
}

func attackModePhrase(v string) string {
	switch v {
	case "unarmed":
		return "an unarmed strike"
	case "grapple":
		return "to grapple"
	case "shove":
		return "to shove"
	}
	return "a weapon attack"
}

func targetPhrase(v string, scene *domain.Scene) string {
	switch {
	case v == d.OptNone:
		return "no one in particular"
	case v == d.OptStay:
		return "staying put"
	case v == d.OptNewPosition:
		return "a new spot"
	case strings.HasPrefix(v, d.ExitPrefix):
		dir := strings.TrimPrefix(v, d.ExitPrefix)
		if scene != nil {
			for _, x := range scene.Exits {
				if x.Direction == dir {
					return fmt.Sprintf("the way %s (%s)", dir, x.Description)
				}
			}
		}
		return "the way " + dir
	case strings.HasPrefix(v, d.ZonePrefix):
		id := strings.TrimPrefix(v, d.ZonePrefix)
		if scene != nil {
			for _, z := range scene.Zones {
				if z.ID == id {
					return "the " + z.Name
				}
			}
		}
		return id
	}
	if scene != nil {
		for _, e := range scene.Entities {
			if e.ID == v {
				return "the " + e.Name
			}
		}
		for _, o := range scene.Objects {
			if o.ID == v {
				return "the " + o.Name
			}
		}
	}
	return v
}
