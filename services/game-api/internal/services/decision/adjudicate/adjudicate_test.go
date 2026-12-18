package adjudicate

import (
	"strings"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	d "github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
)

func scene(inCombat bool) *domain.Scene {
	return &domain.Scene{
		ID:    "scene_ledge",
		Zones: []domain.SceneZone{{ID: "zone_ledge", Name: "Ledge"}, {ID: "zone_cave", Name: "Cave Mouth"}},
		Entities: []domain.Entity{
			{ID: "kobold_1", Name: "Kobold", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, Visible: true, KnownToPlayer: true, Stats: &domain.MinimalStats{AC: 12}},
			{ID: "guard", Name: "Guard", Kind: domain.EntityNPC, Disposition: domain.DispositionSuspicious, Visible: true, KnownToPlayer: true},
		},
		Objects: []domain.SceneObject{{ID: "obj_rope", Name: "Frayed Rope"}},
		Exits: []domain.SceneExit{
			{Direction: "south", TargetSceneID: "scene_valley", Description: "a goat trail"},
			{Direction: "north", TargetSceneID: "scene_cave", Description: "an iron gate", Locked: true},
		},
		InCombat: inCombat,
	}
}

// peaceful is scene() with the kobold calmed: no hostiles, so no combat.
func peaceful() *domain.Scene {
	s := scene(false)
	s.Entities[0].Disposition = domain.DispositionNeutral
	return s
}

func rogue() *domain.PlayerCharacter {
	return &domain.PlayerCharacter{ID: "pc_1", Name: "Kael", ClassName: "Rogue", Position: domain.CharacterPosition{SceneID: "scene_ledge", ZoneID: "zone_ledge"}}
}

func pick(v string, conf float64) d.Pick { return d.Pick{Value: v, Confidence: conf, Asked: true} }
func yes() d.Flag                        { return d.Flag{Yes: true, P: 0.95, Confidence: 0.95, Asked: true} }
func no() d.Flag                         { return d.Flag{Yes: false, P: 0.05, Confidence: 0.95, Asked: true} }
func lvl(v int) d.Level                  { return d.Level{Value: v, Raw: float64(v), Confidence: 0.8, Asked: true} }

func structure(main string) d.TurnStructure {
	return d.TurnStructure{Main: pick(main, 0.95), Bonus: pick(d.ActNone, 0.95), Moving: no(), Talking: no(), Looking: no(), Recalling: no()}
}

func change(p *domain.AdjudicationPlan, typ string) *domain.StateChange {
	for i := range p.StateChanges {
		if p.StateChanges[i].Type == typ {
			return &p.StateChanges[i]
		}
	}
	return nil
}

// --- DC ladder & contracts --------------------------------------------------

func TestDCLadder(t *testing.T) {
	for level, want := range []int{5, 10, 15, 20, 25, 30} {
		if got := DC(level); got != want {
			t.Errorf("level %d → DC %d, want %d", level, got, want)
		}
	}
	if DC(-1) != 5 || DC(9) != 30 {
		t.Error("DC should clamp")
	}
}

func TestInfluenceWithRollUsesSkillAbilityAndLadder(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9), Skill: pick("persuasion", 0.9),
		NeedsRoll: yes(), Difficulty: lvl(2), Advantage: pick("advantage", 0.8),
	}}}
	res := Adjudicate(dec, scene(false), rogue(), nil)
	if len(res.Steps) != 1 {
		t.Fatalf("steps: %+v", res.Steps)
	}
	p := res.Steps[0].Plan
	if p.Resolution != domain.ResolutionAbilityCheck || p.Check == nil {
		t.Fatalf("plan %+v", p)
	}
	if p.Check.Ability != "charisma" || p.Check.Skill != "persuasion" || p.Check.DC != 15 || p.Check.AdvantageState != "advantage" {
		t.Errorf("check %+v", p.Check)
	}
	c := change(p, "npc_disposition_changed")
	if c == nil || c.TargetID != "guard" || c.NewValue != "neutral" {
		t.Errorf("suspicious guard should shift to neutral on success: %+v", c)
	}
	ai := res.Steps[0].Intent.ActionIntents[0]
	if ai.Type != "influence" || len(ai.TargetEntityIDs) != 1 || ai.TargetEntityIDs[0] != "guard" {
		t.Errorf("intent %+v", ai)
	}
}

func TestIntimidationSuccessMakesTargetAfraid(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9), Skill: pick("intimidation", 0.9),
		NeedsRoll: yes(), Difficulty: lvl(3),
	}}}
	p := Adjudicate(dec, scene(false), rogue(), nil).Steps[0].Plan
	if c := change(p, "npc_disposition_changed"); c == nil || c.NewValue != "afraid" {
		t.Errorf("intimidation → afraid, got %+v", c)
	}
}

func TestInfluenceWithoutRollIsConversationOnly(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9), Skill: pick("persuasion", 0.9),
		NeedsRoll: no(), Difficulty: lvl(1),
	}}}
	p := Adjudicate(dec, scene(false), rogue(), nil).Steps[0].Plan
	if p.Resolution != domain.ResolutionConversationOnly || p.Check != nil || len(p.StateChanges) != 0 {
		t.Errorf("no-roll influence should be conversation only with no free disposition shift: %+v", p)
	}
}

func TestContractOverridesSkillAndDC(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9), Skill: pick("persuasion", 0.9),
		NeedsRoll: yes(), Difficulty: lvl(1),
	}}}
	contracts := []domain.DMContract{{Active: true, ProposedChecks: []domain.ProposedCheck{{Ability: "charisma", Skill: "deception", DC: 18}}}}
	p := Adjudicate(dec, scene(false), rogue(), contracts).Steps[0].Plan
	if p.Check.Skill != "deception" || p.Check.DC != 18 {
		t.Errorf("contract should override skill+DC within the action's allowed skills: %+v", p.Check)
	}

	// A contract check whose skill the action can't use is ignored.
	contracts[0].ProposedChecks[0].Skill = "athletics"
	p = Adjudicate(dec, scene(false), rogue(), contracts).Steps[0].Plan
	if p.Check.Skill != "persuasion" || p.Check.DC != 10 {
		t.Errorf("out-of-action contract skill should not apply: %+v", p.Check)
	}
}

// --- Attacks ----------------------------------------------------------------

func TestWeaponAttackIsAttackRollWithAdvantage(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9), Advantage: pick("disadvantage", 0.7),
	}}}
	st := Adjudicate(dec, scene(true), rogue(), nil).Steps[0]
	if st.Plan.Resolution != domain.ResolutionAttackRoll || st.Plan.Check == nil || st.Plan.Check.AdvantageState != "disadvantage" {
		t.Fatalf("attack plan %+v", st.Plan)
	}
	if st.Plan.RollFormula() != "2d20kl1" {
		t.Errorf("disadvantage formula: %s", st.Plan.RollFormula())
	}
	if st.Intent.ActionIntents[0].Type != "attack" || st.Intent.ActionIntents[0].TargetEntityIDs[0] != "kobold_1" {
		t.Errorf("intent %+v", st.Intent)
	}
	if len(st.Plan.StateChanges) != 0 {
		t.Error("weapon damage is rolled by the orchestrator, not previewed")
	}
}

func TestShoveIsAthleticsVsTargetACAndKnocksProne(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("shove", 0.95), Advantage: pick("normal", 0.8),
	}}}
	p := Adjudicate(dec, scene(true), rogue(), nil).Steps[0].Plan
	if p.Resolution != domain.ResolutionAbilityCheck || p.Check.Skill != "athletics" || p.Check.Ability != "strength" || p.Check.DC != 12 {
		t.Errorf("shove check %+v", p.Check)
	}
	if c := change(p, "condition_added"); c == nil || c.TargetID != "kobold_1" || c.NewValue != "prone" {
		t.Errorf("shove → prone: %+v", c)
	}
}

func TestGrappleAddsGrappled(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("grapple", 0.95),
	}}}
	p := Adjudicate(dec, scene(true), rogue(), nil).Steps[0].Plan
	if c := change(p, "condition_added"); c == nil || c.NewValue != "grappled" {
		t.Errorf("grapple: %+v", c)
	}
}

// --- Movement ---------------------------------------------------------------

func moveDecision(dest string) *d.TurnDecision {
	ts := structure(d.ActNone)
	ts.Moving = yes()
	return &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{{
		Step: d.StepMove, Action: "move", Target: pick(dest, 0.9), Elevated: yes(), Cover: no(),
	}}}
}

func TestMoveThroughExitChangesScene(t *testing.T) {
	st := Adjudicate(moveDecision("exit:south"), scene(false), rogue(), nil).Steps[0]
	if st.Plan.Resolution != domain.ResolutionAutomaticSuccess {
		t.Fatalf("plan %+v", st.Plan)
	}
	if c := change(st.Plan, "scene_changed"); c == nil || c.NewValue != "scene_valley" {
		t.Errorf("scene change %+v", c)
	}
	if st.Intent.ActionIntents[0].Type != "move" {
		t.Error("move intent type should be 'move' for the orchestrator's movement fallback")
	}
}

func TestLockedExitFails(t *testing.T) {
	p := Adjudicate(moveDecision("exit:north"), scene(false), rogue(), nil).Steps[0].Plan
	if p.Resolution != domain.ResolutionAutomaticFailure || !strings.Contains(p.ReasonIfImpossible, "locked") || len(p.StateChanges) != 0 {
		t.Errorf("locked exit: %+v", p)
	}
}

func TestMoveToZoneAssigns(t *testing.T) {
	p := Adjudicate(moveDecision("zone:zone_cave"), scene(false), rogue(), nil).Steps[0].Plan
	if c := change(p, "zone_assigned"); c == nil || c.TargetID != "player" || c.NewValue != "zone_cave" {
		t.Errorf("zone assign %+v", c)
	}
}

func TestNewPositionCreatesTaggedZoneAwaitingName(t *testing.T) {
	st := Adjudicate(moveDecision(d.OptNewPosition), scene(true), rogue(), nil).Steps[0]
	if !st.NeedsZoneName {
		t.Error("new position should ask the narrator for a name")
	}
	c := change(st.Plan, "zone_created")
	if c == nil || c.Field != "zone_ledge" {
		t.Fatalf("zone_created should be adjacent to current zone: %+v", c)
	}
	nv, ok := c.NewValue.(map[string]any)
	if !ok || nv["tags"] == nil {
		t.Fatalf("zone_created NewValue should carry name+tags: %#v", c.NewValue)
	}
	if tags := nv["tags"].([]string); len(tags) != 1 || tags[0] != "elevated" {
		t.Errorf("tags %v", tags)
	}
	if change(st.Plan, "zone_assigned") == nil {
		t.Error("player should be assigned to the new zone")
	}

	SetZoneName(&st, "Chandelier")
	if c := change(st.Plan, "zone_created"); c.NewValue.(map[string]any)["name"] != "Chandelier" {
		t.Errorf("name not applied: %#v", c.NewValue)
	}
	if c := change(st.Plan, "zone_assigned"); c.NewValue != "Chandelier" {
		t.Errorf("assignment should use the zone name: %#v", c.NewValue)
	}
}

func TestStayProducesNoStep(t *testing.T) {
	if res := Adjudicate(moveDecision(d.OptStay), scene(false), rogue(), nil); len(res.Steps) != 0 {
		t.Errorf("stay: %+v", res.Steps)
	}
}

// --- Other actions ----------------------------------------------------------

func TestHideDodgeDisengage(t *testing.T) {
	hide := &d.TurnDecision{Structure: structure(d.ActHide), Steps: []d.StepDetail{{Step: d.StepMain, Action: d.ActHide, NeedsRoll: yes(), Difficulty: lvl(2)}}}
	p := Adjudicate(hide, scene(true), rogue(), nil).Steps[0].Plan
	if p.Check == nil || p.Check.Skill != "stealth" || p.Check.Ability != "dexterity" {
		t.Errorf("hide check %+v", p.Check)
	}
	if c := change(p, "condition_added"); c == nil || c.TargetID != "player" || c.NewValue != "hidden" {
		t.Errorf("hide → hidden: %+v", c)
	}

	for action, cond := range map[string]string{d.ActDodge: "dodging", d.ActDisengage: "disengaged"} {
		dec := &d.TurnDecision{Structure: structure(action), Steps: []d.StepDetail{{Step: d.StepMain, Action: action}}}
		p := Adjudicate(dec, scene(true), rogue(), nil).Steps[0].Plan
		if p.Resolution != domain.ResolutionAutomaticSuccess {
			t.Errorf("%s resolution %s", action, p.Resolution)
		}
		if c := change(p, "condition_added"); c == nil || c.NewValue != cond {
			t.Errorf("%s → %s: %+v", action, cond, c)
		}
	}
}

func TestUtilizeWithRawAbility(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActUtilize), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActUtilize, Target: pick("obj_rope", 0.9), Skill: pick("strength", 0.8), NeedsRoll: yes(), Difficulty: lvl(3),
	}}}
	st := Adjudicate(dec, scene(false), rogue(), nil).Steps[0]
	if st.Plan.Check.Ability != "strength" || st.Plan.Check.Skill != "" || st.Plan.Check.DC != 20 {
		t.Errorf("raw ability check %+v", st.Plan.Check)
	}
	if st.Intent.ActionIntents[0].TargetObjectIDs[0] != "obj_rope" {
		t.Errorf("object target %+v", st.Intent.ActionIntents[0])
	}
}

func TestRoutineActionWithoutRollAutoSucceeds(t *testing.T) {
	dec := &d.TurnDecision{Structure: structure(d.ActSearch), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActSearch, Target: pick(d.OptNone, 0.9), Skill: pick("perception", 0.9), NeedsRoll: no(), Difficulty: lvl(1),
	}}}
	p := Adjudicate(dec, scene(false), rogue(), nil).Steps[0].Plan
	if p.Resolution != domain.ResolutionAutomaticSuccess || p.Check != nil {
		t.Errorf("routine search: %+v", p)
	}
}

func TestBonusCunningActionOnlyForRogues(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Bonus = pick(d.ActDisengage, 0.9)
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9)},
		{Step: d.StepBonus, Action: d.ActDisengage},
	}}
	if p := Adjudicate(dec, scene(true), rogue(), nil).Steps[1].Plan; !p.ActionPossible {
		t.Errorf("rogue may disengage as a bonus action: %+v", p)
	}
	fighter := rogue()
	fighter.ClassName = "Fighter"
	p := Adjudicate(dec, scene(true), fighter, nil).Steps[1].Plan
	if p.ActionPossible || p.Resolution != domain.ResolutionAutomaticFailure {
		t.Errorf("fighter can't disengage as bonus: %+v", p)
	}
}

func TestTalkIsConversationOnly(t *testing.T) {
	ts := structure(d.ActNone)
	ts.Talking = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{{Step: d.StepTalk, Action: "talk", Target: pick("guard", 0.9)}}}
	st := Adjudicate(dec, scene(false), rogue(), nil).Steps[0]
	if st.Plan.Resolution != domain.ResolutionConversationOnly || st.Intent.SpeechActs[0].TargetEntityID != "guard" {
		t.Errorf("talk: %+v %+v", st.Plan, st.Intent)
	}
}

// --- Combat free-action conversion ------------------------------------------

func lookStep(roll bool) d.StepDetail {
	f := no()
	if roll {
		f = yes()
	}
	return d.StepDetail{Step: d.StepLook, Action: "look", Target: pick(d.OptNone, 0.9), Skill: pick("perception", 0.9), NeedsRoll: f, Difficulty: lvl(2)}
}

func TestCombatLookWithRollBecomesSearchWhenMainFree(t *testing.T) {
	ts := structure(d.ActNone)
	ts.Looking = yes()
	res := Adjudicate(&d.TurnDecision{Structure: ts, Steps: []d.StepDetail{lookStep(true)}}, scene(true), rogue(), nil)
	st := res.Steps[0]
	if st.Plan.Resolution != domain.ResolutionAbilityCheck || st.Intent.ActionIntents[0].Type != "search" || !st.UsesMainAction {
		t.Errorf("free look with roll in combat should become the Search action: %+v / %+v", st.Plan, st.Intent)
	}
}

func TestCombatLookIsPassiveWhenMainActionTaken(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Looking = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9)},
		lookStep(true),
	}}
	look := Adjudicate(dec, scene(true), rogue(), nil).Steps[1]
	if look.Plan.Resolution != domain.ResolutionAutomaticSuccess || look.Plan.Check != nil || !look.Passive {
		t.Errorf("look should be passive when the action is spent: %+v", look.Plan)
	}
}

func TestExplorationLookKeepsItsCheck(t *testing.T) {
	ts := structure(d.ActSearch)
	ts.Looking = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMain, Action: d.ActSearch, Target: pick(d.OptNone, 0.9), Skill: pick("survival", 0.9), NeedsRoll: yes(), Difficulty: lvl(2)},
		lookStep(true),
	}}
	look := Adjudicate(dec, peaceful(), rogue(), nil).Steps[1]
	if look.Plan.Resolution != domain.ResolutionAbilityCheck || look.Passive {
		t.Errorf("outside combat a look keeps its own check: %+v", look.Plan)
	}
}

func TestUpkeepExpiresTurnConditionsAndAttackRevealsHidden(t *testing.T) {
	pc := rogue()
	pc.Conditions = []domain.Condition{{Name: "dodging"}, {Name: "hidden"}, {Name: "poisoned"}}

	idle := &d.TurnDecision{Structure: structure(d.ActNone)}
	var removed []any
	for _, c := range Adjudicate(idle, scene(true), pc, nil).Upkeep {
		if c.Type != "condition_removed" || c.TargetID != "player" {
			t.Errorf("unexpected upkeep %+v", c)
		}
		removed = append(removed, c.NewValue)
	}
	if len(removed) != 1 || removed[0] != "dodging" {
		t.Errorf("idle turn should only expire dodging, got %v", removed)
	}

	attack := &d.TurnDecision{Structure: structure(d.ActAttack), Steps: []d.StepDetail{{
		Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9),
	}}}
	removed = nil
	for _, c := range Adjudicate(attack, scene(true), pc, nil).Upkeep {
		removed = append(removed, c.NewValue)
	}
	if len(removed) != 2 || removed[1] != "hidden" {
		t.Errorf("attacking should also reveal the hidden attacker, got %v", removed)
	}
}

func TestSceneExitResolvesLast(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Moving = yes()
	ts.Looking = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMove, Action: "move", Target: pick("exit:south", 0.9), Elevated: no(), Cover: no()},
		{Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("shove", 0.9)},
		lookStep(false),
	}}
	var order []d.StepName
	for _, st := range Adjudicate(dec, scene(true), rogue(), nil).Steps {
		order = append(order, st.Name)
	}
	want := []d.StepName{d.StepMain, d.StepLook, d.StepMove}
	if strings.Join(stepNames(order), ",") != strings.Join(stepNames(want), ",") {
		t.Errorf("leaving the scene must be the last step: got %v", order)
	}
}

func TestZoneMoveStillResolvesFirst(t *testing.T) {
	ts := structure(d.ActAttack)
	ts.Moving = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMove, Action: "move", Target: pick("zone:zone_cave", 0.9)},
		{Step: d.StepMain, Action: d.ActAttack, Target: pick("kobold_1", 0.9), AttackMode: pick("weapon", 0.9)},
	}}
	if first := Adjudicate(dec, scene(true), rogue(), nil).Steps[0].Name; first != d.StepMove {
		t.Errorf("repositioning within the scene happens before acting, got %s first", first)
	}
}

func stepNames(ns []d.StepName) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = string(n)
	}
	return out
}

func TestInCombatWhenHostilesPresent(t *testing.T) {
	s := scene(false)
	if !InCombat(s) {
		t.Error("a visible hostile means combat, even without the InCombat flag")
	}
	s.Entities[0].Disposition = domain.DispositionDead
	if InCombat(s) {
		t.Error("dead hostiles don't count")
	}
	s.InCombat = true
	if !InCombat(s) {
		t.Error("explicit flag wins")
	}
}

func TestWeakAdvantageLeansRollNormally(t *testing.T) {
	sd := d.StepDetail{Step: d.StepMain, Action: d.ActInfluence, Target: pick("guard", 0.9), Skill: pick("intimidation", 0.9), NeedsRoll: yes(), Difficulty: lvl(2),
		Advantage: d.Pick{Value: "disadvantage", Confidence: 0.38, Probs: map[string]float64{"disadvantage": 0.59, "normal": 0.39, "advantage": 0.02}, Asked: true}}
	dec := &d.TurnDecision{Structure: structure(d.ActInfluence), Steps: []d.StepDetail{sd}}
	if a := Adjudicate(dec, scene(false), rogue(), nil).Steps[0].Plan.Check.AdvantageState; a != "normal" {
		t.Errorf("0.59 disadvantage is not 'clearly' hindered: got %s", a)
	}
	sd.Advantage.Probs = map[string]float64{"disadvantage": 0.88, "normal": 0.07, "advantage": 0.05}
	dec.Steps[0] = sd
	if a := Adjudicate(dec, scene(false), rogue(), nil).Steps[0].Plan.Check.AdvantageState; a != "disadvantage" {
		t.Errorf("0.88 disadvantage should apply: got %s", a)
	}
}

func TestLockedExitAlsoResolvesLast(t *testing.T) {
	ts := structure(d.ActUtilize)
	ts.Moving = yes()
	dec := &d.TurnDecision{Structure: ts, Steps: []d.StepDetail{
		{Step: d.StepMove, Action: "move", Target: pick("exit:north", 0.9)},
		{Step: d.StepMain, Action: d.ActUtilize, Target: pick("obj_rope", 0.9), Skill: pick("strength", 0.9), NeedsRoll: yes(), Difficulty: lvl(3)},
	}}
	steps := Adjudicate(dec, scene(false), rogue(), nil).Steps
	if steps[0].Name != d.StepMain || steps[1].Name != d.StepMove || steps[1].Plan.ActionPossible {
		t.Errorf("try the door first, then discover it's locked: %v then %v", steps[0].Name, steps[1].Name)
	}
}

func TestExitWithoutTargetIsImpossible(t *testing.T) {
	s := scene(false)
	s.Exits = []domain.SceneExit{{Direction: "west", Description: "into the storm"}}
	dec := &d.TurnDecision{Structure: structure(d.ActNone), Steps: []d.StepDetail{{Step: d.StepMove, Action: "move", Target: pick("exit:west", 0.9)}}}
	if p := Adjudicate(dec, s, rogue(), nil).Steps[0].Plan; p.ActionPossible || len(p.StateChanges) != 0 {
		t.Errorf("an exit to nowhere can't be taken: %+v", p)
	}
}

func TestContractOnlyGovernsRelatedChecks(t *testing.T) {
	contracts := []domain.DMContract{{Active: true, ProposedChecks: []domain.ProposedCheck{{Ability: "wisdom", Skill: "perception", DC: 12}}}}
	force := d.StepDetail{Step: d.StepMain, Action: d.ActUtilize, Target: pick("obj_rope", 0.9), Skill: pick("strength", 0.9), NeedsRoll: yes(), Difficulty: lvl(3)}
	dec := &d.TurnDecision{Structure: structure(d.ActUtilize), Steps: []d.StepDetail{force}}
	if c := Adjudicate(dec, scene(false), rogue(), contracts).Steps[0].Plan.Check; c.Ability != "strength" || c.DC != 20 {
		t.Errorf("a perception promise must not govern forcing a door: %+v", c)
	}

	look := d.StepDetail{Step: d.StepMain, Action: d.ActSearch, Target: pick("none", 0.9), Skill: pick("perception", 0.9), NeedsRoll: no()}
	dec = &d.TurnDecision{Structure: structure(d.ActSearch), Steps: []d.StepDetail{look}}
	if c := Adjudicate(dec, scene(false), rogue(), contracts).Steps[0].Plan.Check; c == nil || c.DC != 12 {
		t.Errorf("a promised check is rolled even if Jev wouldn't: %+v", c)
	}
}
