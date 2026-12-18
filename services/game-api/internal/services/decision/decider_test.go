package decision

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func ledgeScene() *domain.Scene {
	return &domain.Scene{
		ID:    "scene_ledge",
		Title: "Kobold Ledge",
		Zones: []domain.SceneZone{{ID: "zone_ledge", Name: "Ledge"}, {ID: "zone_cave", Name: "Cave Mouth"}},
		Entities: []domain.Entity{
			{ID: "kobold_2", Name: "Kobold Archer", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, Visible: true, KnownToPlayer: true},
			{ID: "kobold_1", Name: "Kobold", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, Visible: true, KnownToPlayer: true},
			{ID: "kobold_dead", Name: "Dead Kobold", Kind: domain.EntityEnemy, Disposition: domain.DispositionDead, Visible: true, KnownToPlayer: true},
			{ID: "ghost", Name: "Hidden Ghost", Kind: domain.EntityCreature, Visible: false},
		},
		Objects:  []domain.SceneObject{{ID: "obj_rope", Name: "Frayed Rope"}},
		Exits:    []domain.SceneExit{{Direction: "south", TargetSceneID: "scene_valley", Description: "a goat trail"}, {Direction: "north", TargetSceneID: "scene_cave", Description: "the cave", Locked: true}},
		InCombat: true,
	}
}

func names(o Options) []string {
	var out []string
	for _, x := range o {
		out = append(out, x.Name)
	}
	return out
}

func TestPass1OptionOrderIsCanonical(t *testing.T) {
	q := Pass1Questions()
	got := names(q["main_action"].Options)
	if got[0] != ActAttack || got[len(got)-1] != ActNone || len(got) != 13 {
		t.Errorf("main action order: %v", got)
	}
	if b := names(q["bonus_action"].Options); b[0] != ActNone {
		t.Errorf("bonus should default-first to none: %v", b)
	}
	for _, f := range []string{"moving", "talking", "looking", "recalling"} {
		if q[f].Type != TypeNoul {
			t.Errorf("%s should be noul", f)
		}
	}
}

func TestTargetOptionsSortedFilteredAndTerminated(t *testing.T) {
	got := names(TargetOptions(ledgeScene(), targetKinds{true, true, true}))
	want := []string{"kobold_1", "kobold_2", "obj_rope", "exit:north", "exit:south", "none", "unclear"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestDestinationOptions(t *testing.T) {
	got := names(DestinationOptions(ledgeScene()))
	want := []string{"exit:north", "exit:south", "zone:zone_cave", "zone:zone_ledge", "new_position", "stay", "unclear"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
}

func TestPlannedStepsOrder(t *testing.T) {
	ts := TurnStructure{
		Main: Pick{Value: ActAttack}, Bonus: Pick{Value: ActHide},
		Moving: Flag{Yes: true}, Talking: Flag{Yes: true}, Looking: Flag{Yes: true}, Recalling: Flag{Yes: true},
	}
	var got []StepName
	for _, s := range PlannedSteps(ts) {
		got = append(got, s.Step)
	}
	want := []StepName{StepMove, StepMain, StepBonus, StepLook, StepRecall, StepTalk}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if len(PlannedSteps(TurnStructure{Main: Pick{Value: ActNone}, Bonus: Pick{Value: ActNone}})) != 0 {
		t.Error("idle turn should have no steps")
	}
}

func questionKeys(qs map[string]Question) []string {
	var ks []string
	for k := range qs {
		ks = append(ks, k)
	}
	return ks
}

func TestPass2QuestionsPerAction(t *testing.T) {
	scene := ledgeScene()
	attack := Pass2Questions(scene, []StepDetail{{Step: StepMain, Action: ActAttack}})
	for _, k := range []string{"main.target", "main.attack_mode", "main.advantage"} {
		if _, ok := attack[k]; !ok {
			t.Errorf("attack missing %s (have %v)", k, questionKeys(attack))
		}
	}
	for _, k := range []string{"main.skill", "main.needs_roll", "main.difficulty"} {
		if _, ok := attack[k]; ok {
			t.Errorf("attack should not ask %s", k)
		}
	}
	if tg := names(attack["main.target"].Options); strings.Contains(strings.Join(tg, ","), "obj_rope") {
		t.Errorf("attack targets should be creatures only: %v", tg)
	}

	infl := Pass2Questions(scene, []StepDetail{{Step: StepMain, Action: ActInfluence}})
	if got := names(infl["main.skill"].Options); !reflect.DeepEqual(got, skillsInfluence) {
		t.Errorf("influence skills %v", got)
	}
	if infl["main.difficulty"].Type != TypeScore || len(infl["main.difficulty"].Levels) != 6 {
		t.Error("influence should ask a 6-level difficulty")
	}

	hide := Pass2Questions(scene, []StepDetail{{Step: StepMain, Action: ActHide}})
	if _, ok := hide["main.skill"]; ok {
		t.Error("hide is always stealth; no skill question")
	}
	if _, ok := hide["main.needs_roll"]; !ok {
		t.Error("hide should ask needs_roll")
	}

	recall := Pass2Questions(scene, []StepDetail{{Step: StepRecall, Action: "recall"}})
	if got := names(recall["recall.skill"].Options); !reflect.DeepEqual(got, skillsStudy) {
		t.Errorf("recall skills %v", got)
	}

	util := Pass2Questions(scene, []StepDetail{{Step: StepMain, Action: ActUtilize}})
	if n := len(util["main.skill"].Options); n != 24 {
		t.Errorf("utilize should offer 18 skills + 6 abilities, got %d", n)
	}

	move := Pass2Questions(scene, []StepDetail{{Step: StepMove, Action: "move"}})
	for _, k := range []string{"move.destination", "move.elevated", "move.cover"} {
		if _, ok := move[k]; !ok {
			t.Errorf("move missing %s", k)
		}
	}
}

// fakeClient answers each question from a table; unknown questions get a
// default. It records how many calls were made.
type fakeClient struct {
	answers map[string]Answer
	calls   []Request
	err     error
}

func f64(v float64) *float64 { return &v }

func (f *fakeClient) Ask(_ context.Context, req Request) (*Response, error) {
	f.calls = append(f.calls, req)
	if f.err != nil {
		return nil, f.err
	}
	out := &Response{Model: "jev-1.16.0", Answers: map[string]Answer{}}
	for name, q := range req.Questions {
		if a, ok := f.answers[name]; ok {
			out.Answers[name] = a
			continue
		}
		switch q.Type {
		case TypeChoice:
			out.Answers[name] = Answer{Type: TypeChoice, Choice: q.Options[0].Name, Confidence: f64(0.9),
				Probabilities: map[string]float64{q.Options[0].Name: 0.9}}
		case TypeNoul:
			out.Answers[name] = Answer{Type: TypeNoul, Noul: f64(0.05)}
		case TypeScore:
			out.Answers[name] = Answer{Type: TypeScore, Score: f64(2), Confidence: f64(0.8)}
		}
	}
	return out, nil
}

func shoveAnswers() map[string]Answer {
	return map[string]Answer{
		"main_action": {Type: TypeChoice, Choice: ActAttack, Confidence: f64(0.95),
			Probabilities: map[string]float64{ActAttack: 0.95, ActUtilize: 0.03, ActInfluence: 0.02}},
		"main.target": {Type: TypeChoice, Choice: "kobold_1", Confidence: f64(0.8),
			Probabilities: map[string]float64{"kobold_1": 0.8, "kobold_2": 0.15, "unclear": 0.05}},
		"main.attack_mode": {Type: TypeChoice, Choice: "shove", Confidence: f64(0.99),
			Probabilities: map[string]float64{"shove": 0.99, "weapon": 0.01}},
		"bonus_action": {Type: TypeChoice, Choice: ActNone, Confidence: f64(0.97), Probabilities: map[string]float64{ActNone: 0.97}},
	}
}

func TestJevDeciderTwoPasses(t *testing.T) {
	fc := &fakeClient{answers: shoveAnswers()}
	d := &JevDecider{Client: fc}
	out, ex, err := d.Decide(context.Background(), TurnInput{Scene: ledgeScene(), Do: "I shove the kobold off the ledge"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(fc.calls) != 2 || len(ex) != 2 {
		t.Fatalf("want 2 calls/exchanges, got %d/%d", len(fc.calls), len(ex))
	}
	if !strings.Contains(fc.calls[0].State, "I shove the kobold off the ledge") {
		t.Error("state should include the player's action")
	}
	if out.Source != "jev" || out.Model != "jev-1.16.0" || out.Partial {
		t.Errorf("decision meta %+v", out)
	}
	if out.Structure.Main.Value != ActAttack || out.Structure.Main.RunnerUp != ActUtilize {
		t.Errorf("main %+v", out.Structure.Main)
	}
	if len(out.Steps) != 1 {
		t.Fatalf("want 1 step, got %+v", out.Steps)
	}
	st := out.Steps[0]
	if st.Target.Value != "kobold_1" || st.Target.RunnerUp != "kobold_2" || st.AttackMode.Value != "shove" {
		t.Errorf("step %+v", st)
	}
	if !st.Advantage.Asked || st.Skill.Asked || st.Difficulty.Asked {
		t.Errorf("asked flags wrong: %+v", st)
	}
}

func TestJevDeciderGateStopsAfterPass1(t *testing.T) {
	fc := &fakeClient{answers: shoveAnswers()}
	d := &JevDecider{Client: fc}
	out, ex, err := d.Decide(context.Background(), TurnInput{Scene: ledgeScene()}, func(TurnStructure) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if !out.Partial || len(fc.calls) != 1 || len(ex) != 1 || out.Steps != nil {
		t.Errorf("gate should stop after pass 1: partial=%v calls=%d", out.Partial, len(fc.calls))
	}
}

func TestJevDeciderMissingAnswerIsError(t *testing.T) {
	fc := &fakeClient{answers: map[string]Answer{"main_action": {Type: TypeChoice}}}
	if _, _, err := (&JevDecider{Client: fc}).Decide(context.Background(), TurnInput{}, nil); err == nil {
		t.Error("empty choice should be an error")
	}
}

func TestLevelRounding(t *testing.T) {
	for raw, want := range map[float64]int{0.2: 0, 2.49: 2, 2.5: 3, 4.6: 5, 7: 5, -1: 0} {
		l, err := level(&Response{Answers: map[string]Answer{"d": {Score: f64(raw)}}}, "d", 6)
		if err != nil || l.Value != want {
			t.Errorf("raw %v → %d, want %d (%v)", raw, l.Value, want, err)
		}
	}
}

type staticDecider struct {
	d   *TurnDecision
	err error
}

func (s staticDecider) Decide(context.Context, TurnInput, Gate) (*TurnDecision, []Exchange, error) {
	return s.d, []Exchange{{Error: "x"}}, s.err
}

func TestFallbackDecider(t *testing.T) {
	fb := &FallbackDecider{
		Primary:   staticDecider{err: errors.New("jev down")},
		Secondary: staticDecider{d: &TurnDecision{Source: "classifier"}},
	}
	d, ex, err := fb.Decide(context.Background(), TurnInput{}, nil)
	if err != nil || d.Source != "classifier" || len(ex) != 2 {
		t.Errorf("fallback: %+v %v %d", d, err, len(ex))
	}

	ok := &FallbackDecider{Primary: staticDecider{d: &TurnDecision{Source: "jev"}}, Secondary: staticDecider{err: errors.New("unused")}}
	if d, _, _ := ok.Decide(context.Background(), TurnInput{}, nil); d.Source != "jev" {
		t.Error("primary success should not fall back")
	}
}

func TestFromIntentResult(t *testing.T) {
	grapple := domain.DNDActionGrapple
	d := FromIntentResult(&domain.IntentResult{
		BasicAction: domain.BasicActionAttack, DNDAction: &grapple, Confidence: 0.7,
		Targets: []domain.IntentTarget{{EntityID: "kobold_1"}},
	}, TurnInput{Scene: ledgeScene()})
	if d.Source != "classifier" || d.Structure.Main.Value != ActAttack || len(d.Steps) != 1 {
		t.Fatalf("grapple: %+v", d)
	}
	if d.Steps[0].AttackMode.Value != "grapple" || d.Steps[0].Target.Value != "kobold_1" {
		t.Errorf("grapple step %+v", d.Steps[0])
	}

	talk := FromIntentResult(&domain.IntentResult{
		BasicAction: domain.BasicActionTalk, Confidence: 0.8,
		ProposedCheck: &domain.ProposedCheck{Ability: "charisma", Skill: "persuasion", DC: 15},
		Targets:       []domain.IntentTarget{{EntityID: "kobold_2"}},
	}, TurnInput{Scene: ledgeScene(), Say: "Lay down your bow."})
	if talk.Structure.Main.Value != ActInfluence {
		t.Fatalf("talk with check should be influence: %+v", talk.Structure.Main)
	}
	st := talk.Steps[0]
	if st.Skill.Value != "persuasion" || !st.NeedsRoll.Yes || st.Difficulty.Value != 2 {
		t.Errorf("influence step %+v", st)
	}

	move := FromIntentResult(&domain.IntentResult{
		BasicAction: domain.BasicActionMove, Confidence: 0.9,
		Targets: []domain.IntentTarget{{Name: "south"}},
	}, TurnInput{Scene: ledgeScene()})
	if len(move.Steps) != 1 || move.Steps[0].Target.Value != "exit:south" {
		t.Errorf("move: %+v", move.Steps)
	}
}

func TestLevelFromCheck(t *testing.T) {
	for dc, want := range map[int]int{5: 0, 10: 1, 12: 1, 13: 2, 15: 2, 20: 3, 25: 4, 30: 5} {
		if got := levelFromCheck(&domain.ProposedCheck{DC: dc}); got != want {
			t.Errorf("DC %d → %d, want %d", dc, got, want)
		}
	}
}

func TestPlannedStepsDropsFreeActionsSubsumedByMain(t *testing.T) {
	// Live playtest: "I carefully check the steps for traps" → main=search
	// AND looking=yes, which rolled Perception twice for one act.
	ts := TurnStructure{Main: Pick{Value: ActSearch}, Bonus: Pick{Value: ActNone}, Looking: Flag{Yes: true}, Recalling: Flag{Yes: true}}
	var got []StepName
	for _, s := range PlannedSteps(ts) {
		got = append(got, s.Step)
	}
	if !reflect.DeepEqual(got, []StepName{StepMain, StepRecall}) {
		t.Errorf("search subsumes looking: %v", got)
	}

	ts.Main = Pick{Value: ActStudy}
	got = nil
	for _, s := range PlannedSteps(ts) {
		got = append(got, s.Step)
	}
	if !reflect.DeepEqual(got, []StepName{StepMain, StepLook}) {
		t.Errorf("study subsumes recalling: %v", got)
	}
}

func TestUnknownCreaturesAreNotTargetsOrCombat(t *testing.T) {
	s := &domain.Scene{Entities: []domain.Entity{{ID: "assassin", Name: "Assassin", Visible: true, Disposition: domain.DispositionHostile}}}
	if got := names(TargetOptions(s, targetKinds{entities: true})); !reflect.DeepEqual(got, []string{OptNone, OptUnclear}) {
		t.Errorf("unnoticed creature offered as a target: %v", got)
	}
	if InCombat(s) {
		t.Error("an unnoticed hostile must not start combat")
	}
}

type fakeClassifier struct{ r domain.IntentResult }

func (f fakeClassifier) Classify(context.Context, string, string, string, string, string, string, string) (*domain.IntentResult, error) {
	r := f.r
	return &r, nil
}

func TestClassifierDeciderHonorsGate(t *testing.T) {
	c := &ClassifierDecider{Classifier: fakeClassifier{domain.IntentResult{BasicAction: domain.BasicActionHide, Confidence: 0.3}}}
	var seen Pick
	d, _, err := c.Decide(context.Background(), TurnInput{Scene: ledgeScene(), Do: "I hide"}, func(ts TurnStructure) bool { seen = ts.Main; return false })
	if err != nil || seen.Value != ActHide || seen.Confidence != 0.3 || !d.Partial || len(d.Steps) != 0 {
		t.Errorf("gate saw %+v, decision %+v, err %v", seen, d, err)
	}
}

func TestClassifierTargets(t *testing.T) {
	in := TurnInput{Scene: ledgeScene()}
	disengage := domain.DNDActionDisengage
	d := FromIntentResult(&domain.IntentResult{DNDAction: &disengage, Confidence: 0.9}, in)
	if d.Steps[0].Target.Value != OptStay || d.Steps[1].Target.Asked {
		t.Errorf("bare disengage should resolve: %+v", d.Steps)
	}
	d = FromIntentResult(&domain.IntentResult{DNDAction: &disengage, Confidence: 0.9, Targets: []domain.IntentTarget{{Name: "rafters"}}}, in)
	if d.Steps[0].Target.Value != OptUnclear {
		t.Errorf("an unmatched destination should ask, not stay put: %+v", d.Steps[0].Target)
	}
	d = FromIntentResult(&domain.IntentResult{BasicAction: domain.BasicActionAttack, Confidence: 0.9, Targets: []domain.IntentTarget{{EntityID: "made_up"}}}, in)
	if d.Steps[0].Target.Value != OptUnclear {
		t.Errorf("made-up target ID should be unclear: %+v", d.Steps[0].Target)
	}
	d = FromIntentResult(&domain.IntentResult{BasicAction: domain.BasicActionAttack, Confidence: 0.9, RequiresClarify: true, ClarifyQuestion: "Which one?"}, in)
	if d.Structure.ClarifyQuestion != "Which one?" || d.Structure.Main.Confidence != 0 {
		t.Errorf("clarify request dropped: %+v", d.Structure)
	}
}

func TestMatchDestinationPrefersZonesOverExitsThatMentionThem(t *testing.T) {
	s := &domain.Scene{
		Exits: []domain.SceneExit{
			{Direction: "Down", Description: "Narrow stairs behind the altar"},
			{Direction: "Up", Description: "A ladder to the belfry"},
			{Direction: "Side door", Description: "Into the yard"},
		},
		Zones: []domain.SceneZone{{ID: "z_altar", Name: "Behind the Altar"}, {ID: "z_cup", Name: "Cupboard"}},
	}
	for name, want := range map[string]string{
		"Altar": "zone:z_altar", "cupboard": "zone:z_cup", "behind the altar": "zone:z_altar",
		"down": "exit:Down", "up the ladder": "exit:Up", "belfry": "exit:Up", "moon": OptUnclear,
		"through the side door.": "exit:Side door",
	} {
		if got := matchDestination(s, []domain.IntentTarget{{Name: name}}); got != want {
			t.Errorf("%q: got %q, want %q", name, got, want)
		}
	}
}
