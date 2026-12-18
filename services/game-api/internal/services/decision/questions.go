package decision

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

// --- Pass 1 -----------------------------------------------------------------

var mainActionOptions = Options{
	{ActAttack, "Attack a creature with a weapon or unarmed strike, including grappling or shoving it."},
	{ActDash, "Spend the turn covering extra ground fast: running, sprinting, fleeing."},
	{ActDisengage, "Carefully withdraw from melee so enemies get no free hit."},
	{ActDodge, "Focus entirely on avoiding incoming attacks."},
	{ActHelp, "Assist an ally's task or distract an enemy to set up an ally's attack."},
	{ActHide, "Try to conceal yourself from notice."},
	{ActInfluence, "Try to change a creature's attitude or get it to do something: persuade, deceive, intimidate, perform, or calm an animal."},
	{ActMagic, "Cast a spell or use a magic item or magical feature."},
	{ActReady, "Prepare an action to trigger when a stated circumstance happens."},
	{ActSearch, "Deliberately examine to discern something: search an area, read someone's intent, check wounds, follow tracks."},
	{ActStudy, "Concentrate to recall or deduce knowledge: lore, history, arcana, religion, nature, or piecing clues together."},
	{ActUtilize, "Physically use or manipulate an object or the environment: open, pull, force, pick a lock, climb, jump, lift, drink."},
	{ActNone, "No deliberate action beyond moving, casual talk, or simply looking around."},
}

var bonusActionOptions = Options{
	{ActNone, "No bonus action."},
	{BonusOffhandAttack, "A second quick attack with an off-hand weapon."},
	{ActDash, "A quick extra dash in addition to the main action."},
	{ActDisengage, "A quick disengage in addition to the main action."},
	{ActHide, "A quick attempt to hide in addition to the main action."},
	{ActMagic, "A quick spell or magical feature in addition to the main action."},
}

const pass1Instructions = `You are reading one player's turn in a D&D 5e (2024 rules) game. The state shows the scene, the character, recent events, and what the player says ("Player says") and does ("Player does").`

// Pass1Questions are the turn-structure questions.
func Pass1Questions() map[string]Question {
	return map[string]Question{
		"main_action": {Type: TypeChoice, Options: mainActionOptions,
			Instructions: pass1Instructions + " Which main action is the player taking this turn? Plain conversation, walking somewhere, or casually looking is \"none\"."},
		"bonus_action": {Type: TypeChoice, Options: bonusActionOptions,
			Instructions: pass1Instructions + " Is the player also taking a separate, additional quick action on top of their main action? Usually \"none\"."},
		"moving": {Type: TypeNoul,
			Instructions: pass1Instructions + " Does the player move, travel, or change position this turn?"},
		"talking": {Type: TypeNoul,
			Instructions: pass1Instructions + " Does the player's character speak aloud in-world this turn?"},
		"looking": {Type: TypeNoul,
			Instructions: pass1Instructions + " Does the player deliberately look, listen, or pay attention to something this turn?"},
		"recalling": {Type: TypeNoul,
			Instructions: pass1Instructions + " Does the player try to remember or recall something their character might know?"},
	}
}

// --- Pass 2 -----------------------------------------------------------------

var (
	skillsInfluence = []string{"persuasion", "deception", "intimidation", "performance", "animal_handling"}
	skillsStudy     = []string{"arcana", "history", "investigation", "nature", "religion"}
	skillsSearch    = []string{"perception", "insight", "medicine", "survival"}
	allSkills       = []string{
		"athletics", "acrobatics", "sleight_of_hand", "stealth",
		"arcana", "history", "investigation", "nature", "religion",
		"animal_handling", "insight", "medicine", "perception", "survival",
		"deception", "intimidation", "performance", "persuasion",
	}
	rawAbilities = []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"}
)

// AllowedSkills returns the skills (and for improvised actions, raw abilities)
// an action may use, in canonical order. Nil means no skill question.
func AllowedSkills(step StepName, action string) []string {
	switch step {
	case StepLook:
		return skillsSearch
	case StepRecall:
		return skillsStudy
	}
	switch action {
	case ActInfluence:
		return skillsInfluence
	case ActStudy:
		return skillsStudy
	case ActSearch:
		return skillsSearch
	case ActUtilize:
		return append(append([]string{}, allSkills...), rawAbilities...)
	}
	return nil
}

// DifficultyLevels is the DC ladder in level order (0..5 → DC 5..30).
var DifficultyLevels = []string{
	"very easy: almost anyone could do it",
	"easy: a little effort or skill",
	"medium: needs real competence",
	"hard: tough even for a skilled adventurer",
	"very hard: only an expert would manage",
	"nearly impossible: legendary feat",
}

var advantageOptions = Options{
	{"normal", "No special edge or hindrance."},
	{"advantage", "Circumstances clearly favor the player: an ally's help, an unaware target, a clever setup."},
	{"disadvantage", "Circumstances clearly hinder the player: darkness, restraint, haste, a wary target."},
}

var attackModeOptions = Options{
	{"weapon", "Strike with a weapon."},
	{"unarmed", "Punch, kick, headbutt."},
	{"grapple", "Grab and hold the target in place."},
	{"shove", "Push the target away or knock it prone."},
}

type targetKinds struct{ entities, objects, exits bool }

// what each step/action may target.
func targetsFor(step StepName, action string) (targetKinds, bool) {
	switch step {
	case StepTalk:
		return targetKinds{entities: true}, true
	case StepLook, StepRecall:
		return targetKinds{true, true, true}, true
	}
	switch action {
	case ActAttack, BonusOffhandAttack, ActInfluence:
		return targetKinds{entities: true}, true
	case ActHelp:
		return targetKinds{entities: true}, true
	case ActSearch, ActStudy, ActUtilize, ActMagic:
		return targetKinds{true, true, true}, true
	}
	return targetKinds{}, false
}

func rollable(step StepName, action string) bool {
	switch step {
	case StepLook, StepRecall:
		return true
	case StepMain, StepBonus:
		switch action {
		case ActInfluence, ActSearch, ActStudy, ActUtilize, ActHide:
			return true
		}
	}
	return false
}

// TargetOptions builds the target list from the scene: noticed living
// entities, objects, then exits, each ID-sorted; "none" and "unclear" last.
func TargetOptions(scene *domain.Scene, k targetKinds) Options {
	var out Options
	if scene == nil {
		return Options{{OptNone, "No particular target."}, {OptUnclear, "The target can't be determined from what the player said."}}
	}
	if k.entities {
		ents := append([]domain.Entity{}, scene.Entities...)
		sort.Slice(ents, func(i, j int) bool { return ents[i].ID < ents[j].ID })
		for _, e := range ents {
			if !e.Visible || !e.KnownToPlayer || e.Disposition == domain.DispositionDead {
				continue
			}
			out = append(out, Option{e.ID, fmt.Sprintf("%s (%s, %s)", e.Name, e.Kind, e.Disposition)})
		}
	}
	if k.objects {
		objs := append([]domain.SceneObject{}, scene.Objects...)
		sort.Slice(objs, func(i, j int) bool { return objs[i].ID < objs[j].ID })
		for _, o := range objs {
			out = append(out, Option{o.ID, o.Name})
		}
	}
	if k.exits {
		out = append(out, exitOptions(scene)...)
	}
	out = append(out,
		Option{OptNone, "No particular target."},
		Option{OptUnclear, "The target can't be determined from what the player said."})
	return out
}

func exitOptions(scene *domain.Scene) Options {
	exits := append([]domain.SceneExit{}, scene.Exits...)
	sort.Slice(exits, func(i, j int) bool { return exits[i].Direction < exits[j].Direction })
	var out Options
	for _, x := range exits {
		out = append(out, Option{ExitPrefix + x.Direction, fmt.Sprintf("Exit %s: %s", x.Direction, x.Description)})
	}
	return out
}

// DestinationOptions: exits, existing zones (ID-sorted), a new position,
// staying put, unclear.
func DestinationOptions(scene *domain.Scene) Options {
	var out Options
	if scene != nil {
		out = append(out, exitOptions(scene)...)
		zones := append([]domain.SceneZone{}, scene.Zones...)
		sort.Slice(zones, func(i, j int) bool { return zones[i].ID < zones[j].ID })
		for _, z := range zones {
			out = append(out, Option{ZonePrefix + z.ID, fmt.Sprintf("Position: %s", z.Name)})
		}
	}
	return append(out,
		Option{OptNewPosition, "A specific new spot in this scene not listed here (e.g. up on a chandelier, behind a pillar)."},
		Option{OptStay, "Stays where they are."},
		Option{OptUnclear, "The destination can't be determined from what the player said."})
}

func skillOptions(skills []string) Options {
	out := make(Options, len(skills))
	for i, s := range skills {
		out[i] = Option{s, strings.ReplaceAll(s, "_", " ")}
	}
	return out
}

// PlannedSteps lists the pass-2 steps implied by a turn structure, in
// resolution order: movement, main, bonus, then free actions.
func PlannedSteps(ts TurnStructure) []StepDetail {
	var steps []StepDetail
	if ts.Moving.Yes {
		steps = append(steps, StepDetail{Step: StepMove, Action: "move"})
	}
	if ts.Main.Value != "" && ts.Main.Value != ActNone {
		steps = append(steps, StepDetail{Step: StepMain, Action: ts.Main.Value})
	}
	if ts.Bonus.Value != "" && ts.Bonus.Value != ActNone {
		steps = append(steps, StepDetail{Step: StepBonus, Action: ts.Bonus.Value})
	}
	// A deliberate Search/Study already is the looking/recalling; asking
	// again would roll twice for one act.
	if ts.Looking.Yes && ts.Main.Value != ActSearch {
		steps = append(steps, StepDetail{Step: StepLook, Action: "look"})
	}
	if ts.Recalling.Yes && ts.Main.Value != ActStudy {
		steps = append(steps, StepDetail{Step: StepRecall, Action: "recall"})
	}
	if ts.Talking.Yes {
		steps = append(steps, StepDetail{Step: StepTalk, Action: "talk"})
	}
	return steps
}

func key(step StepName, field string) string { return string(step) + "." + field }

// Pass2Questions builds the detail questions for the planned steps.
func Pass2Questions(scene *domain.Scene, steps []StepDetail) map[string]Question {
	qs := map[string]Question{}
	for _, st := range steps {
		label := describeStep(st)
		if st.Step == StepMove {
			qs[key(st.Step, "destination")] = Question{Type: TypeChoice, Options: DestinationOptions(scene),
				Instructions: "The player is moving this turn. Where to?"}
			qs[key(st.Step, "elevated")] = Question{Type: TypeNoul,
				Instructions: "Is the place the player is moving to raised above the ground (a ledge, balcony, chandelier, rooftop)?"}
			qs[key(st.Step, "cover")] = Question{Type: TypeNoul,
				Instructions: "Does the place the player is moving to give cover from attacks (behind a pillar, overturned table, wall)?"}
			continue
		}
		if k, ok := targetsFor(st.Step, st.Action); ok {
			qs[key(st.Step, "target")] = Question{Type: TypeChoice, Options: TargetOptions(scene, k),
				Instructions: fmt.Sprintf("The player is %s. What or whom is it directed at?", label)}
		}
		if st.Step == StepMain && st.Action == ActAttack {
			qs[key(st.Step, "attack_mode")] = Question{Type: TypeChoice, Options: attackModeOptions,
				Instructions: "The player is attacking. How?"}
		}
		if skills := AllowedSkills(st.Step, st.Action); len(skills) > 0 {
			qs[key(st.Step, "skill")] = Question{Type: TypeChoice, Options: skillOptions(skills),
				Instructions: fmt.Sprintf("The player is %s. Which skill or ability best fits how they're doing it?", label)}
		}
		if rollable(st.Step, st.Action) {
			qs[key(st.Step, "needs_roll")] = Question{Type: TypeNoul,
				Instructions: fmt.Sprintf("The player is %s. Is the outcome genuinely uncertain AND would failure have a meaningful consequence? Routine tasks for a competent adventurer in calm conditions are not.", label)}
			qs[key(st.Step, "difficulty")] = Question{Type: TypeScore, Levels: DifficultyLevels,
				Instructions: fmt.Sprintf("The player is %s. How hard is it?", label)}
		}
		if rollable(st.Step, st.Action) || st.Action == ActAttack || st.Action == BonusOffhandAttack {
			qs[key(st.Step, "advantage")] = Question{Type: TypeChoice, Options: advantageOptions,
				Instructions: fmt.Sprintf("The player is %s. Do circumstances give them an edge or a hindrance?", label)}
		}
	}
	return qs
}

func describeStep(st StepDetail) string {
	switch st.Step {
	case StepLook:
		return "looking or paying attention to something"
	case StepRecall:
		return "trying to recall knowledge"
	case StepTalk:
		return "speaking"
	}
	switch st.Action {
	case ActAttack, BonusOffhandAttack:
		return "attacking"
	case ActInfluence:
		return "trying to influence someone"
	case ActSearch:
		return "searching or examining"
	case ActStudy:
		return "studying or reasoning something out"
	case ActUtilize:
		return "using or manipulating something physically"
	case ActHide:
		return "trying to hide"
	case ActHelp:
		return "helping"
	case ActMagic:
		return "using magic"
	}
	return "acting"
}

// RenderState formats the Jev `state` for a turn.
func RenderState(in TurnInput) string {
	var b strings.Builder
	section := func(title, body string) {
		if strings.TrimSpace(body) == "" {
			return
		}
		fmt.Fprintf(&b, "## %s\n%s\n\n", title, strings.TrimSpace(body))
	}
	section("Scene", in.SceneSummary)
	if in.Scene != nil {
		if InCombat(in.Scene) {
			section("Combat", "Combat is underway.")
		}
		var exits []string
		for _, x := range in.Scene.Exits {
			lock := ""
			if x.Locked {
				lock = " (locked)"
			}
			exits = append(exits, fmt.Sprintf("- %s: %s%s", x.Direction, x.Description, lock))
		}
		section("Exits", strings.Join(exits, "\n"))
	}
	section("Creatures", in.EntityList)
	section("Objects", in.ObjectList)
	section("Character", in.CharacterSummary)
	section("Recent events", in.RecentHistory)
	fmt.Fprintf(&b, "## Player says\n%q\n\n## Player does\n%q\n", in.Say, in.Do)
	return b.String()
}
