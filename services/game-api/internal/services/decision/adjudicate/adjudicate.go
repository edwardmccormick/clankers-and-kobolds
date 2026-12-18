// Package adjudicate turns a Jev TurnDecision into deterministic resolution
// steps. Pure functions: no I/O, no LLM. See decision-engine-jev.md.
package adjudicate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	d "github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
)

// Step is one resolvable piece of a turn. Each runs through the existing
// validate → roll → state.Resolve → Mutator.Apply path.
type Step struct {
	Name   d.StepName
	Action string
	Intent *domain.ParsedIntent
	Plan   *domain.AdjudicationPlan

	// NeedsZoneName: the plan creates a new zone whose name the narrator
	// must supply via SetZoneName before mutation.
	NeedsZoneName bool
	// UsesMainAction: a combat free action that consumed the main action.
	UsesMainAction bool
	// Passive: a free action resolved without a roll (narrate the obvious).
	Passive bool
	// ViaExit: a move through a scene exit; always resolves last.
	ViaExit bool
}

// Result is the adjudicated turn.
type Result struct {
	// Upkeep changes apply unconditionally before the steps: expiring
	// turn-scoped conditions and revealing a hidden attacker.
	Upkeep []domain.StateChange
	Steps  []Step
}

// turnScoped conditions last until the start of the player's next turn.
var turnScoped = []string{"dodging", "disengaged"}

// DC maps a difficulty level (0..5) onto the 5e DC ladder.
func DC(level int) int {
	return 5 * (max(0, min(5, level)) + 1)
}

var skillAbility = map[string]string{
	"athletics":  "strength",
	"acrobatics": "dexterity", "sleight_of_hand": "dexterity", "stealth": "dexterity",
	"arcana": "intelligence", "history": "intelligence", "investigation": "intelligence", "nature": "intelligence", "religion": "intelligence",
	"animal_handling": "wisdom", "insight": "wisdom", "medicine": "wisdom", "perception": "wisdom", "survival": "wisdom",
	"deception": "charisma", "intimidation": "charisma", "performance": "charisma", "persuasion": "charisma",
}

var rawAbilities = []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}

// Adjudicate resolves a decision against the scene. Steps come back in
// resolution order: movement, main, bonus, then free actions.
func Adjudicate(dec *d.TurnDecision, scene *domain.Scene, pc *domain.PlayerCharacter, contracts []domain.DMContract) Result {
	var res Result
	if dec == nil || scene == nil {
		return res
	}
	mainUsed := dec.Structure.Main.Value != "" && dec.Structure.Main.Value != d.ActNone
	res.Upkeep = upkeep(dec, pc)

	for _, sd := range dec.Steps {
		var st *Step
		switch sd.Step {
		case d.StepMove:
			st = moveStep(sd, scene, pc)
		case d.StepMain:
			st = actionStep(sd, scene, contracts)
		case d.StepBonus:
			st = bonusStep(sd, scene, pc, contracts)
		case d.StepLook, d.StepRecall:
			st = freeCheckStep(sd, scene, contracts, &mainUsed)
		case d.StepTalk:
			st = talkStep(sd)
		}
		if st != nil {
			res.Steps = append(res.Steps, *st)
		}
	}
	// Leaving the scene ends the turn here, so it resolves last; everything
	// the player does on the way out happens first. Repositioning within the
	// scene stays first.
	slices.SortStableFunc(res.Steps, func(a, b Step) int {
		return boolInt(leavesScene(a)) - boolInt(leavesScene(b))
	})
	return res
}

// InCombat reports whether the action economy applies.
func InCombat(scene *domain.Scene) bool { return d.InCombat(scene) }

// leavesScene: a move through an exit, successful or not (a locked door
// should be discovered after whatever the player does first).
func leavesScene(st Step) bool { return st.ViaExit }

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func upkeep(dec *d.TurnDecision, pc *domain.PlayerCharacter) []domain.StateChange {
	if pc == nil {
		return nil
	}
	has := func(name string) bool {
		return slices.ContainsFunc(pc.Conditions, func(c domain.Condition) bool { return strings.EqualFold(c.Name, name) })
	}
	var out []domain.StateChange
	for _, name := range turnScoped {
		if has(name) {
			out = append(out, domain.StateChange{Type: "condition_removed", TargetID: "player", Field: "conditions", NewValue: name, Description: name + " ends"})
		}
	}
	attacking := slices.ContainsFunc(dec.Steps, func(s d.StepDetail) bool {
		return s.Action == d.ActAttack || s.Action == d.BonusOffhandAttack
	})
	if attacking && has("hidden") {
		out = append(out, domain.StateChange{Type: "condition_removed", TargetID: "player", Field: "conditions", NewValue: "hidden", Description: "attacking reveals you"})
	}
	return out
}

func newPlan(r domain.ResolutionType) *domain.AdjudicationPlan {
	return &domain.AdjudicationPlan{ActionPossible: true, Resolution: r}
}

func impossible(reason string) *domain.AdjudicationPlan {
	return &domain.AdjudicationPlan{ActionPossible: false, ReasonIfImpossible: reason, Resolution: domain.ResolutionAutomaticFailure}
}

// intentFor builds the ParsedIntent for a step, sorting the target into
// entity/object lists.
func intentFor(typ, desc, target string, scene *domain.Scene) *domain.ParsedIntent {
	ai := domain.ActionIntent{Type: typ, Description: desc, TargetEntityIDs: []string{}, TargetObjectIDs: []string{}}
	if isEntity(scene, target) {
		ai.TargetEntityIDs = []string{target}
	} else if isObject(scene, target) {
		ai.TargetObjectIDs = []string{target}
	}
	return &domain.ParsedIntent{ActionIntents: []domain.ActionIntent{ai}}
}

func isEntity(scene *domain.Scene, id string) bool {
	return slices.ContainsFunc(scene.Entities, func(e domain.Entity) bool { return e.ID == id })
}

func isObject(scene *domain.Scene, id string) bool {
	return slices.ContainsFunc(scene.Objects, func(o domain.SceneObject) bool { return o.ID == id })
}

func entity(scene *domain.Scene, id string) *domain.Entity {
	for i := range scene.Entities {
		if scene.Entities[i].ID == id {
			return &scene.Entities[i]
		}
	}
	return nil
}

// minEdgeProb is how sure Jev must be before advantage or disadvantage
// applies: the question asks whether circumstances *clearly* favor or hinder.
const minEdgeProb = 0.7

func advantage(sd d.StepDetail) string {
	switch v := sd.Advantage.Value; v {
	case "advantage", "disadvantage":
		if p, ok := sd.Advantage.Probs[v]; ok && p < minEdgeProb {
			return "normal"
		}
		return v
	}
	return "normal"
}

// --- Movement ---------------------------------------------------------------

func moveStep(sd d.StepDetail, scene *domain.Scene, pc *domain.PlayerCharacter) *Step {
	dest := sd.Target.Value
	st := &Step{Name: d.StepMove, Action: "move", Intent: intentFor("move", "move to "+dest, "", scene)}
	switch {
	case dest == d.OptStay || dest == d.OptUnclear || dest == "":
		return nil
	case strings.HasPrefix(dest, d.ExitPrefix):
		st.ViaExit = true
		dir := strings.TrimPrefix(dest, d.ExitPrefix)
		for _, x := range scene.Exits {
			if x.Direction != dir {
				continue
			}
			if x.Locked {
				st.Plan = impossible(fmt.Sprintf("The way %s (%s) is locked.", dir, x.Description))
				return st
			}
			if x.TargetSceneID == "" {
				st.Plan = impossible(fmt.Sprintf("The way %s (%s) doesn't lead anywhere you can go right now.", dir, x.Description))
				return st
			}
			st.Intent.ActionIntents[0].Description = fmt.Sprintf("leave %s: %s", dir, x.Description)
			st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
			st.Plan.StateChanges = []domain.StateChange{{
				Type: "scene_changed", TargetID: "player", Field: "sceneId",
				OldValue: scene.ID, NewValue: x.TargetSceneID, Description: "Leaves " + dir,
			}}
			return st
		}
		st.Plan = impossible("There is no exit that way.")
		return st
	case strings.HasPrefix(dest, d.ZonePrefix):
		zone := strings.TrimPrefix(dest, d.ZonePrefix)
		st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
		st.Plan.StateChanges = []domain.StateChange{{
			Type: "zone_assigned", TargetID: "player", Field: "zoneId",
			OldValue: pc.Position.ZoneID, NewValue: zone, Description: "Moves to " + zone,
		}}
		return st
	case dest == d.OptNewPosition:
		var tags []string
		if sd.Elevated.Yes {
			tags = append(tags, "elevated")
		}
		if sd.Cover.Yes {
			tags = append(tags, "cover")
		}
		st.NeedsZoneName = true
		st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
		st.Plan.StateChanges = []domain.StateChange{
			{Type: "zone_created", TargetID: scene.ID, Field: pc.Position.ZoneID,
				NewValue: map[string]any{"name": "", "tags": tags}, Description: "A new position in the scene"},
			{Type: "zone_assigned", TargetID: "player", Field: "zoneId", OldValue: pc.Position.ZoneID, NewValue: ""},
		}
		return st
	}
	return nil
}

// SetZoneName fills in the narrator-supplied name for a new_position step.
func SetZoneName(st *Step, name string) {
	if st == nil || st.Plan == nil {
		return
	}
	for i := range st.Plan.StateChanges {
		c := &st.Plan.StateChanges[i]
		switch c.Type {
		case "zone_created":
			if nv, ok := c.NewValue.(map[string]any); ok {
				nv["name"] = name
			}
			c.Description = "New position: " + name
		case "zone_assigned":
			if st.NeedsZoneName {
				c.NewValue = name
			}
		}
	}
	st.NeedsZoneName = false
}

// --- Main / bonus actions ---------------------------------------------------

func actionStep(sd d.StepDetail, scene *domain.Scene, contracts []domain.DMContract) *Step {
	target := sd.Target.Value
	st := &Step{Name: sd.Step, Action: sd.Action, Intent: intentFor(sd.Action, sd.Action, target, scene)}

	switch sd.Action {
	case d.ActAttack, d.BonusOffhandAttack:
		st.Intent = intentFor("attack", sd.Action, target, scene)
		st.Plan = attackPlan(sd, scene, target)
	case d.ActInfluence:
		st.Plan = checkPlan(sd, contracts, domain.ResolutionConversationOnly)
		if st.Plan.Check != nil {
			if c := dispositionShift(entity(scene, target), st.Plan.Check.Skill); c != nil {
				st.Plan.StateChanges = append(st.Plan.StateChanges, *c)
			}
		}
	case d.ActSearch, d.ActStudy, d.ActUtilize:
		st.Plan = checkPlan(sd, contracts, domain.ResolutionAutomaticSuccess)
	case d.ActHide:
		sd.Skill = d.Pick{Value: "stealth", Confidence: 1, Asked: true}
		st.Plan = checkPlan(sd, contracts, domain.ResolutionAutomaticSuccess)
		st.Plan.StateChanges = append(st.Plan.StateChanges, condition("player", "hidden"))
	case d.ActDodge:
		st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
		st.Plan.StateChanges = []domain.StateChange{condition("player", "dodging")}
	case d.ActDisengage:
		st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
		st.Plan.StateChanges = []domain.StateChange{condition("player", "disengaged")}
	default: // dash, help, magic, ready: narration only in v1
		st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
	}
	st.Plan.Consequences = consequences(sd.Action, scene, target)
	return st
}

func bonusStep(sd d.StepDetail, scene *domain.Scene, pc *domain.PlayerCharacter, contracts []domain.DMContract) *Step {
	switch sd.Action {
	case d.ActDash, d.ActDisengage, d.ActHide:
		if !strings.EqualFold(pc.ClassName, "rogue") {
			return &Step{Name: d.StepBonus, Action: sd.Action,
				Intent: intentFor(sd.Action, "bonus "+sd.Action, "", scene),
				Plan:   impossible(fmt.Sprintf("Only a rogue's Cunning Action allows %s as a bonus action.", sd.Action))}
		}
	}
	return actionStep(sd, scene, contracts)
}

func attackPlan(sd d.StepDetail, scene *domain.Scene, target string) *domain.AdjudicationPlan {
	mode := sd.AttackMode.Value
	switch mode {
	case "grapple", "shove":
		dc := 10
		if e := entity(scene, target); e != nil && e.Stats != nil && e.Stats.AC > 0 {
			dc = e.Stats.AC // v1 approximation of the 2024 save; see spec
		}
		p := newPlan(domain.ResolutionAbilityCheck)
		p.Check = &domain.CheckRequirement{Ability: "strength", Skill: "athletics", DC: dc, AdvantageState: advantage(sd), Reason: mode}
		cond := "grappled"
		if mode == "shove" {
			cond = "prone"
		}
		p.StateChanges = []domain.StateChange{condition(target, cond)}
		return p
	}
	p := newPlan(domain.ResolutionAttackRoll)
	p.Check = &domain.CheckRequirement{Ability: "strength", AdvantageState: advantage(sd), Reason: "attack"}
	return p
}

// checkPlan: a skill check when a roll is needed, otherwise noRoll.
func checkPlan(sd d.StepDetail, contracts []domain.DMContract, noRoll domain.ResolutionType) *domain.AdjudicationPlan {
	if !needsRoll(sd, contracts) {
		return newPlan(noRoll)
	}
	skill := sd.Skill.Value
	dc := DC(sd.Difficulty.Value)
	allowed := d.AllowedSkills(sd.Step, sd.Action)
	if sd.Action == d.ActHide {
		allowed = []string{"stealth"}
	}
	if pc := contractCheck(contracts, allowed, sd.Action, skill); pc != nil {
		skill = pc.Skill
		if pc.DC > 0 {
			dc = pc.DC
		}
	}
	p := newPlan(domain.ResolutionAbilityCheck)
	p.Check = &domain.CheckRequirement{DC: dc, AdvantageState: advantage(sd), Reason: sd.Action}
	switch {
	case slices.Contains(rawAbilities, skill):
		p.Check.Ability = skill
	case skillAbility[skill] != "":
		p.Check.Ability = skillAbility[skill]
		p.Check.Skill = skill
	default:
		p.Check.Ability = "wisdom"
	}
	return p
}

// needsRoll: Jev says so, or the DM already promised a check for this skill.
func needsRoll(sd d.StepDetail, contracts []domain.DMContract) bool {
	return sd.NeedsRoll.Yes || findCheck(contracts, func(s string) bool { return s == sd.Skill.Value }) != nil
}

// contractCheck returns the active contract check that governs this action.
// DM promises win over Jev's difficulty. A promise about the chosen skill
// comes first; otherwise one about any skill the action allows replaces it,
// except for Utilize, which allows every skill and so would match promises
// about something else entirely.
func contractCheck(contracts []domain.DMContract, allowed []string, action, skill string) *domain.ProposedCheck {
	if pc := findCheck(contracts, func(s string) bool { return s == skill }); pc != nil {
		return pc
	}
	if action == d.ActUtilize {
		return nil
	}
	return findCheck(contracts, func(s string) bool { return slices.Contains(allowed, s) })
}

func findCheck(contracts []domain.DMContract, match func(skill string) bool) *domain.ProposedCheck {
	for _, c := range contracts {
		if !c.Active {
			continue
		}
		for i := range c.ProposedChecks {
			if pc := &c.ProposedChecks[i]; pc.Skill != "" && match(pc.Skill) {
				return pc
			}
		}
	}
	return nil
}

// Attitude ladder for a successful Influence check.
var dispositionUp = map[domain.Disposition]domain.Disposition{
	domain.DispositionHostile:    domain.DispositionSuspicious,
	domain.DispositionSuspicious: domain.DispositionNeutral,
	domain.DispositionUnknown:    domain.DispositionNeutral,
	domain.DispositionNeutral:    domain.DispositionFriendly,
	domain.DispositionAfraid:     domain.DispositionNeutral,
}

func dispositionShift(e *domain.Entity, skill string) *domain.StateChange {
	if e == nil {
		return nil
	}
	next, ok := dispositionUp[e.Disposition]
	if skill == "intimidation" {
		next, ok = domain.DispositionAfraid, e.Disposition != domain.DispositionAfraid
	}
	if !ok {
		return nil
	}
	return &domain.StateChange{
		Type: "npc_disposition_changed", TargetID: e.ID, Field: "disposition",
		OldValue: string(e.Disposition), NewValue: string(next),
		Description: fmt.Sprintf("%s becomes %s", e.Name, next),
	}
}

func condition(target, name string) domain.StateChange {
	return domain.StateChange{Type: "condition_added", TargetID: target, Field: "conditions", NewValue: name, Description: name}
}

func consequences(action string, scene *domain.Scene, target string) domain.Consequences {
	name := target
	if e := entity(scene, target); e != nil {
		name = e.Name
	}
	switch action {
	case d.ActInfluence:
		return domain.Consequences{OnSuccess: []string{name + " is swayed"}, OnFailure: []string{name + " is unmoved"}}
	case d.ActSearch, d.ActStudy:
		return domain.Consequences{OnSuccess: []string{"learns something useful"}, OnFailure: []string{"critical information still surfaces, at a cost; otherwise nothing new"}}
	}
	return domain.Consequences{}
}

// --- Free actions -----------------------------------------------------------

func freeCheckStep(sd d.StepDetail, scene *domain.Scene, contracts []domain.DMContract, mainUsed *bool) *Step {
	asAction := d.ActSearch
	if sd.Step == d.StepRecall {
		asAction = d.ActStudy
	}
	st := &Step{Name: sd.Step, Action: sd.Action, Intent: intentFor(sd.Action, sd.Action, sd.Target.Value, scene)}

	if InCombat(scene) && needsRoll(sd, contracts) {
		if *mainUsed {
			// The action is spent: only what's obvious.
			st.Passive = true
			st.Plan = newPlan(domain.ResolutionAutomaticSuccess)
			return st
		}
		*mainUsed = true
		st.UsesMainAction = true
		st.Intent.ActionIntents[0].Type = asAction
	}
	st.Plan = checkPlan(sd, contracts, domain.ResolutionAutomaticSuccess)
	st.Passive = st.Plan.Check == nil
	st.Plan.Consequences = consequences(asAction, scene, sd.Target.Value)
	return st
}

func talkStep(sd d.StepDetail) *Step {
	target := sd.Target.Value
	if target == d.OptNone || target == d.OptUnclear {
		target = ""
	}
	return &Step{
		Name: d.StepTalk, Action: "talk",
		Intent: &domain.ParsedIntent{SpeechActs: []domain.SpeechAct{{TargetEntityID: target, Intent: "talk"}}},
		Plan:   newPlan(domain.ResolutionConversationOnly),
	}
}
