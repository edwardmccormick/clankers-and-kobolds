package turn

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision/adjudicate"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/narration"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

// scriptedDecider returns a fixed decision, honoring the gate like JevDecider.
type scriptedDecider struct {
	dec       decision.TurnDecision
	err       error
	gateCalls int
}

func (s *scriptedDecider) Decide(_ context.Context, _ decision.TurnInput, gate decision.Gate) (*decision.TurnDecision, []decision.Exchange, error) {
	if s.err != nil {
		return nil, []decision.Exchange{{Error: s.err.Error()}}, s.err
	}
	out := s.dec
	s.gateCalls++
	if gate != nil && !gate(out.Structure) {
		out.Partial, out.Steps = true, nil
	}
	return &out, []decision.Exchange{{Request: decision.Request{State: "s"}}}, nil
}

type recordingEvents struct {
	mockEventRepo
	types []domain.GameEventType
}

func (r *recordingEvents) Append(_ context.Context, _ string, t domain.GameEventType, _ any) error {
	r.types = append(r.types, t)
	return nil
}

func p(v string, c float64) decision.Pick { return decision.Pick{Value: v, Confidence: c, Asked: true} }

var (
	yesFlag = decision.Flag{Yes: true, P: 0.95, Confidence: 0.95, Asked: true}
	noFlag  = decision.Flag{P: 0.05, Confidence: 0.95, Asked: true}
)

func decisionScene() *domain.Scene {
	s := testSceneUnlockedDoor()
	s.Entities = []domain.Entity{{ID: "guard", Name: "Gate Guard", Kind: domain.EntityNPC, Disposition: domain.DispositionSuspicious, Visible: true, KnownToPlayer: true}}
	s.Exits = []domain.SceneExit{{Direction: "east", TargetSceneID: "scene_market", Description: "to the market"}}
	return s
}

func decisionOrchestrator(dec decision.Decider, scene *domain.Scene) (*Orchestrator, *mockMessageRepo, *recordingEvents, *mockCharRepo) {
	sceneRepo := &mockSceneRepo{scene: scene}
	charRepo := &mockCharRepo{char: testChar()}
	msgs := &mockMessageRepo{}
	events := &recordingEvents{}
	o := &Orchestrator{
		TurnRepo: &mockTurnRepo{}, MessageRepo: msgs, EventRepo: events,
		SceneRepo: sceneRepo, CharRepo: charRepo, EntityRepo: &mockEntityRepo{},
		Mutator:        state.NewMutator(sceneRepo, charRepo, &mockEntityRepo{}),
		DecisionEngine: EngineJev,
		Decider:        dec,
		DecisionPolicy: adjudicate.DefaultPolicy(),
		// Narrator nil: the decision path falls back to a plain summary.
	}
	return o, msgs, events, charRepo
}

func submit(t *testing.T, o *Orchestrator, say, do string) *domain.SubmitTurnResponse {
	t.Helper()
	resp, err := o.SubmitTurn(context.Background(), domain.SubmitTurnRequest{CampaignID: "camp_test", CharacterID: "char_test", SceneID: "scene_test", Say: say, Do: do})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// A screen left open while someone else restarted the adventure.
func TestTurnFromAnOutdatedSceneIsRefused(t *testing.T) {
	o, msgs, _, _ := decisionOrchestrator(nil, decisionScene())
	_, err := o.SubmitTurn(context.Background(), domain.SubmitTurnRequest{CampaignID: "camp_test", CharacterID: "char_test", SceneID: "scene_crypt", Do: "attack"})
	if !errors.Is(err, domain.ErrSceneChanged) {
		t.Fatalf("got %v, want ErrSceneChanged", err)
	}
	if len(msgs.saved) != 0 {
		t.Error("a refused turn must leave nothing behind")
	}
}

func hasMessage(resp *domain.SubmitTurnResponse, speaker domain.MessageSpeaker, substr string) bool {
	for _, m := range resp.Messages {
		if m.Speaker == speaker && strings.Contains(m.Content, substr) {
			return true
		}
	}
	return false
}

func structureFor(main string) decision.TurnStructure {
	return decision.TurnStructure{Main: p(main, 0.95), Bonus: p(decision.ActNone, 0.95), Moving: noFlag, Talking: noFlag, Looking: noFlag, Recalling: noFlag}
}

func TestDecisionTurnInfluenceRollsAndRecords(t *testing.T) {
	ts := structureFor(decision.ActInfluence)
	ts.Talking = yesFlag
	dec := &scriptedDecider{dec: decision.TurnDecision{Source: "jev", Model: "jev-1.16.0", Structure: ts, Steps: []decision.StepDetail{
		{Step: decision.StepMain, Action: decision.ActInfluence, Target: p("guard", 0.9), Skill: p("persuasion", 0.9),
			NeedsRoll: yesFlag, Difficulty: decision.Level{Value: 2, Asked: true}, Advantage: p("normal", 0.9)},
		{Step: decision.StepTalk, Action: "talk", Target: p("guard", 0.9)},
	}}}
	o, msgs, events, _ := decisionOrchestrator(dec, decisionScene())

	resp := submit(t, o, "Let us through, friend. The baron sent us.", "")

	if len(resp.RollEvents) != 1 || resp.RollEvents[0].Purpose != "persuasion check (DC 15)" {
		t.Fatalf("want one persuasion roll, got %+v", resp.RollEvents)
	}
	if !hasMessage(resp, domain.SpeakerDice, "persuasion check (DC 15)") {
		t.Error("missing dice message")
	}
	if !hasMessage(resp, domain.SpeakerDebug, "[go-adjudicator] main/influence") {
		t.Error("missing adjudicator debug message")
	}
	if !hasMessage(resp, domain.SpeakerNarrator, "talk to Gate Guard: success via conversation_only") {
		t.Errorf("stub narration should summarize every step; got %+v", resp.Messages)
	}
	want := map[domain.GameEventType]bool{EventDecisionRequested: false, EventDecisionAnswered: false, EventDecisionMade: false, domain.EventAdjudicationPlanned: false}
	for _, et := range events.types {
		if _, ok := want[et]; ok {
			want[et] = true
		}
	}
	for et, seen := range want {
		if !seen {
			t.Errorf("event %s not recorded", et)
		}
	}
	if len(msgs.saved) == 0 {
		t.Error("messages should be saved")
	}
}

func TestDecisionTurnLowConfidenceAsksTemplateQuestion(t *testing.T) {
	ts := structureFor(decision.ActAttack)
	ts.Main = decision.Pick{Value: decision.ActAttack, RunnerUp: decision.ActInfluence, Confidence: 0.4, Asked: true}
	dec := &scriptedDecider{dec: decision.TurnDecision{Source: "jev", Structure: ts, Steps: []decision.StepDetail{
		{Step: decision.StepMain, Action: decision.ActAttack, Target: p("guard", 0.9), AttackMode: p("weapon", 0.9)},
	}}}
	o, _, events, _ := decisionOrchestrator(dec, decisionScene())

	resp := submit(t, o, "", "I get in the guard's face")

	if !hasMessage(resp, domain.SpeakerDM, "Did you mean to attack, or to try to influence someone?") {
		t.Errorf("want template clarification, got %+v", resp.Messages)
	}
	if len(resp.RollEvents) != 0 || len(resp.StateEvents) != 0 {
		t.Error("a clarification must not roll or change state")
	}
	found := false
	for _, et := range events.types {
		found = found || et == EventClarifyRequested
	}
	if !found {
		t.Error("clarification_requested event not recorded")
	}
}

func TestDecisionTurnMoveThroughExitChangesScene(t *testing.T) {
	ts := structureFor(decision.ActNone)
	ts.Moving = yesFlag
	dec := &scriptedDecider{dec: decision.TurnDecision{Source: "jev", Structure: ts, Steps: []decision.StepDetail{
		{Step: decision.StepMove, Action: "move", Target: p("exit:east", 0.9), Elevated: noFlag, Cover: noFlag},
	}}}
	o, _, _, chars := decisionOrchestrator(dec, decisionScene())

	resp := submit(t, o, "", "I head east to the market")

	var changed bool
	for _, e := range resp.StateEvents {
		changed = changed || e.Type == domain.StateSceneChanged
	}
	if !changed || chars.char.Position.SceneID != "scene_market" {
		t.Errorf("expected scene change to scene_market; events=%+v pos=%+v", resp.StateEvents, chars.char.Position)
	}
}

func TestDecisionTurnDeciderErrorIsReported(t *testing.T) {
	o, _, _, _ := decisionOrchestrator(&scriptedDecider{err: errors.New("jev down and no fallback")}, decisionScene())
	resp := submit(t, o, "", "I wave")
	if !hasMessage(resp, domain.SpeakerDebug, "Decision failed: jev down and no fallback") {
		t.Errorf("got %+v", resp.Messages)
	}
}

func TestLegacyEngineIgnoresDecider(t *testing.T) {
	dec := &scriptedDecider{dec: decision.TurnDecision{Structure: structureFor(decision.ActNone)}}
	o, _, _, _ := decisionOrchestrator(dec, decisionScene())
	o.DecisionEngine = EngineLegacy

	resp := submit(t, o, "", "I wave")
	if dec.gateCalls != 0 {
		t.Error("legacy engine must not call the decider")
	}
	if !hasMessage(resp, domain.SpeakerNarrator, "No LLM provider available") {
		t.Errorf("legacy path with no LLM should hit the stub response, got %+v", resp.Messages)
	}
}

func TestDecisionTurnLeavingTheSceneResolvesLast(t *testing.T) {
	ts := structureFor(decision.ActAttack)
	ts.Moving = yesFlag
	ts.Talking = yesFlag
	dec := &scriptedDecider{dec: decision.TurnDecision{Source: "jev", Structure: ts, Steps: []decision.StepDetail{
		{Step: decision.StepMove, Action: "move", Target: p("exit:east", 0.9)},
		{Step: decision.StepMain, Action: decision.ActAttack, Target: p("guard", 0.9), AttackMode: p("shove", 0.9), Advantage: p("normal", 0.9)},
		{Step: decision.StepTalk, Action: "talk", Target: p("guard", 0.9)},
	}}}
	o, _, _, chars := decisionOrchestrator(dec, decisionScene())
	resp := submit(t, o, "", "I shove the guard and run east")

	if !hasMessage(resp, domain.SpeakerDebug, "[go-adjudicator] main/attack") {
		t.Error("the shove must resolve before leaving the scene")
	}
	if chars.char.Position.SceneID != "scene_market" {
		t.Error("the player should still leave")
	}
	var summary string
	for _, m := range resp.Messages {
		if m.Speaker == domain.SpeakerNarrator {
			summary = m.Content
		}
	}
	shove, talk, move := strings.Index(summary, "main attack"), strings.Index(summary, "talk to Gate Guard"), strings.Index(summary, "move: success")
	if shove < 0 || talk < 0 || move < 0 || !(shove < move && talk < move) {
		t.Errorf("everything done on the way out resolves before leaving; got %q", summary)
	}
}

func TestDescribeResultOmitsDCForAttacks(t *testing.T) {
	st := &adjudicate.Step{Name: decision.StepMain, Action: "attack", Intent: &domain.ParsedIntent{},
		Plan: &domain.AdjudicationPlan{Resolution: domain.ResolutionAttackRoll, Check: &domain.CheckRequirement{DC: 5}}}
	if s := describeResult(decisionScene(), st, &state.Outcome{Roll: &domain.RollEvent{Total: 12}}); strings.Contains(s, "DC") {
		t.Errorf("attacks roll against AC, not DC: %q", s)
	}
}

type cannedRouter struct{ prompts []string }

func (c *cannedRouter) Complete(_ context.Context, r llm.ModelRequest) (*llm.ModelResponse, error) {
	c.prompts = append(c.prompts, r.Prompt)
	return &llm.ModelResponse{Text: `{"messages":[]}`}, nil
}

func TestFailedSearchTellsNarratorToFailForward(t *testing.T) {
	dec := &scriptedDecider{dec: decision.TurnDecision{Source: "jev", Structure: structureFor(decision.ActSearch), Steps: []decision.StepDetail{
		{Step: decision.StepMain, Action: decision.ActSearch, Target: p("none", 0.9), Skill: p("perception", 0.9), NeedsRoll: yesFlag, Difficulty: decision.Level{Value: 5, Asked: true}},
	}}}
	for i := 0; i < 50; i++ { // DC 30: only a natural 20 succeeds
		o, _, _, _ := decisionOrchestrator(dec, decisionScene())
		router := &cannedRouter{}
		o.Narrator = narration.NewNarrator(router)
		resp := submit(t, o, "", "I search the altar")
		if hasMessage(resp, domain.SpeakerDice, "Failure") {
			if !strings.Contains(router.prompts[0], "failed forward") {
				t.Errorf("fail-forward guidance missing: %s", router.prompts[0])
			}
			return
		}
	}
	t.Fatal("no failed roll in 50 tries")
}

func TestBonusAttackSkipsTargetKilledByMainAttack(t *testing.T) {
	for i := 0; i < 60; i++ { // until the main attack hits
		s := decisionScene()
		s.Entities[0].HP = &domain.HitPoints{Current: 1, Max: 1}
		ts := structureFor(decision.ActAttack)
		ts.Bonus = p(decision.BonusOffhandAttack, 0.9)
		dec := &scriptedDecider{dec: decision.TurnDecision{Structure: ts, Steps: []decision.StepDetail{
			{Step: decision.StepMain, Action: decision.ActAttack, Target: p("guard", 0.9), AttackMode: p("weapon", 0.9)},
			{Step: decision.StepBonus, Action: decision.BonusOffhandAttack, Target: p("guard", 0.9)},
		}}}
		o, _, _, _ := decisionOrchestrator(dec, s)
		resp := submit(t, o, "", "I stab twice")
		if !hasMessage(resp, domain.SpeakerNarrator, "already dead") {
			continue
		}
		if len(resp.RollEvents) != 2 { // attack + damage
			t.Errorf("rolled against a corpse: %+v", resp.RollEvents)
		}
		return
	}
	t.Fatal("main attack never killed the guard")
}
