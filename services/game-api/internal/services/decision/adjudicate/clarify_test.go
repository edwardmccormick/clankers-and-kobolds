package adjudicate

import (
	"strings"
	"testing"

	d "github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
)

func unsure(v, runner string, conf float64) d.Pick {
	return d.Pick{Value: v, RunnerUp: runner, Confidence: conf, Asked: true}
}

func TestConfidentTurnNeedsNoClarification(t *testing.T) {
	ts := structure(d.ActAttack)
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9),
	}}}
	pol := DefaultPolicy()
	if c := pol.AfterPass1(ts, scene(true)); c != nil {
		t.Errorf("pass 1: %+v", c)
	}
	if c := pol.AfterPass2(dec, scene(true)); c != nil {
		t.Errorf("pass 2: %+v", c)
	}
}

func TestOneUnsureAnswerUsesTemplate(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Main = unsure(d.ActAttack, d.ActInfluence, 0.55) // below main_action's 0.6
	c := DefaultPolicy().AfterPass1(ts, scene(true))
	if c == nil || c.UseLLM {
		t.Fatalf("want template clarification, got %+v", c)
	}
	if c.Question != "Did you mean to attack, or to try to influence someone?" {
		t.Errorf("question: %q", c.Question)
	}
}

func TestUnsureTargetTemplateUsesNames(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: unsure("guard", "kobold_1", 0.45),
	}}}
	c := DefaultPolicy().AfterPass2(dec, scene(false))
	if c == nil || c.UseLLM || c.Question != "Did you mean the Guard, or the Kobold?" {
		t.Errorf("got %+v", c)
	}
}

func TestDMJudgmentsNeverAskThePlayer(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9),
		Skill: unsure("persuasion", "deception", 0.3), Advantage: unsure("normal", "advantage", 0.3),
		NeedsRoll:  d.Flag{Yes: true, P: 0.52, Confidence: 0.52, Asked: true},
		Difficulty: d.Level{Value: 2, Confidence: 0.2, Asked: true},
	}}}
	if c := DefaultPolicy().AfterPass2(dec, scene(false)); c != nil {
		t.Errorf("skill/advantage/roll/difficulty are the DM's call: %+v", c)
	}
}

func TestTwoUnsureAnswersEscalateToLLM(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Main = unsure(d.ActAttack, d.ActInfluence, 0.5)
	ts.Bonus = unsure(d.ActHide, d.ActNone, 0.4)
	c := DefaultPolicy().AfterPass1(ts, scene(true))
	if c == nil || !c.UseLLM || len(c.Reasons) != 2 {
		t.Errorf("want LLM escalation with 2 reasons, got %+v", c)
	}
	if c.Question == "" {
		t.Error("escalation should still carry a template fallback question")
	}
}

func TestUnclearTargetEscalates(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick(d.OptUnclear, 0.9), AttackMode: pick("weapon", 0.9),
	}}}
	c := DefaultPolicy().AfterPass2(dec, scene(true))
	if c == nil || !c.UseLLM || !strings.Contains(strings.Join(c.Reasons, ";"), "unclear") {
		t.Errorf("got %+v", c)
	}
}

func TestContradictionEscalates(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick(d.OptNone, 0.9), AttackMode: pick("weapon", 0.9),
	}}}
	c := DefaultPolicy().AfterPass2(dec, scene(true))
	if c == nil || !c.UseLLM {
		t.Errorf("attack with no target is a contradiction: %+v", c)
	}
}

func TestPolicyFromYAML(t *testing.T) {
	pol, err := ParsePolicy([]byte("thresholds:\n  main_action: 0.8\n  target: 0.3\n"))
	if err != nil {
		t.Fatal(err)
	}
	if pol.Threshold("main_action") != 0.8 || pol.Threshold("target") != 0.3 || pol.Threshold("bonus_action") != 0.5 {
		t.Errorf("thresholds %+v", pol)
	}
}

func moveTurn(probs map[string]float64) d.TurnStructure {
	ts := structure(d.ActNone)
	ts.Moving = yes()
	ts.Main = d.Pick{Value: d.ActNone, Confidence: probs[d.ActNone], RunnerUp: d.ActDisengage, Probs: probs, Asked: true}
	return ts
}

func TestExplorationPoolsMovementFlavoredActions(t *testing.T) {
	// Live Jev, "I slip out through the chapel doors": split across
	// none/disengage/dash. Outside combat those are the same thing.
	ts := moveTurn(map[string]float64{d.ActNone: 0.48, d.ActDisengage: 0.27, d.ActDash: 0.25})
	if c := DefaultPolicy().AfterPass1(ts, peaceful()); c != nil {
		t.Errorf("exploration movement should not ask: %+v", c)
	}
}

func TestCombatAsksJustMoveOrDisengage(t *testing.T) {
	ts := moveTurn(map[string]float64{d.ActNone: 0.48, d.ActDisengage: 0.27, d.ActDash: 0.25})
	c := DefaultPolicy().AfterPass1(ts, scene(true))
	if c == nil || c.UseLLM || c.Question != "Did you mean to just move, or to disengage?" {
		t.Errorf("in combat the difference matters (opportunity attacks): %+v", c)
	}
}

func TestClassifierQuestionIsAsked(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.ClarifyQuestion = "Which one?"
	if c := DefaultPolicy().AfterPass1(ts, scene(true)); c == nil || c.Question != "Which one?" || c.UseLLM {
		t.Errorf("got %+v", c)
	}
}
