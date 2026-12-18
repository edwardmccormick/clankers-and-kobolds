package domain

type ParsedIntent struct {
	SpeechActs    []SpeechAct    `json:"speechActs"`
	ActionIntents []ActionIntent `json:"actionIntents"`
	Ambiguity     Ambiguity      `json:"ambiguity"`
}

type SpeechAct struct {
	TargetEntityID string `json:"targetEntityId,omitempty"`
	TargetName     string `json:"targetName,omitempty"`
	Content        string `json:"content"`
	Intent         string `json:"intent"`
}

type ActionIntent struct {
	Type            string   `json:"type"`
	Description     string   `json:"description"`
	TargetEntityIDs []string `json:"targetEntityIds"`
	TargetObjectIDs []string `json:"targetObjectIds"`
	RiskLevel       string   `json:"riskLevel"`
}

type Ambiguity struct {
	RequiresClarification bool   `json:"requiresClarification"`
	Question              string `json:"question,omitempty"`
}

// Constrained intent vocabulary (E3)

type BasicAction string

const (
	BasicActionNone      BasicAction = "none"
	BasicActionTalk      BasicAction = "talk"
	BasicActionMove      BasicAction = "move"
	BasicActionInspect   BasicAction = "inspect"
	BasicActionUseObject BasicAction = "use_object"
	BasicActionAttack    BasicAction = "attack"
	BasicActionDefend    BasicAction = "defend"
	BasicActionHide      BasicAction = "hide"
	BasicActionSneak     BasicAction = "sneak"
	BasicActionCast      BasicAction = "cast"
	BasicActionHelp      BasicAction = "help"
	BasicActionWait      BasicAction = "wait"
	BasicActionSearch    BasicAction = "search"
	BasicActionTravel    BasicAction = "travel"
	BasicActionAskDM     BasicAction = "ask_dm"
)

type DNDAction string

const (
	DNDActionAttack    DNDAction = "attack"
	DNDActionCastSpell DNDAction = "cast_spell"
	DNDActionDash      DNDAction = "dash"
	DNDActionDisengage DNDAction = "disengage"
	DNDActionDodge     DNDAction = "dodge"
	DNDActionHelp      DNDAction = "help"
	DNDActionHide      DNDAction = "hide"
	DNDActionReady     DNDAction = "ready"
	DNDActionSearch    DNDAction = "search"
	DNDActionUseObject DNDAction = "use_object"
	DNDActionGrapple   DNDAction = "grapple"
	DNDActionShove     DNDAction = "shove"
	DNDActionImprovise DNDAction = "improvise"
)

type Ability string

const (
	AbilityStrength     Ability = "strength"
	AbilityDexterity    Ability = "dexterity"
	AbilityConstitution Ability = "constitution"
	AbilityIntelligence Ability = "intelligence"
	AbilityWisdom       Ability = "wisdom"
	AbilityCharisma     Ability = "charisma"
)

type SkillName string

const (
	SkillAcrobatics     SkillName = "acrobatics"
	SkillAnimalHandling SkillName = "animal_handling"
	SkillArcana         SkillName = "arcana"
	SkillAthletics      SkillName = "athletics"
	SkillDeception      SkillName = "deception"
	SkillHistory        SkillName = "history"
	SkillInsight        SkillName = "insight"
	SkillIntimidation   SkillName = "intimidation"
	SkillInvestigation  SkillName = "investigation"
	SkillMedicine       SkillName = "medicine"
	SkillNature         SkillName = "nature"
	SkillPerception     SkillName = "perception"
	SkillPerformance    SkillName = "performance"
	SkillPersuasion     SkillName = "persuasion"
	SkillReligion       SkillName = "religion"
	SkillSleightOfHand  SkillName = "sleight_of_hand"
	SkillStealth        SkillName = "stealth"
	SkillSurvival       SkillName = "survival"
)

type IntentTarget struct {
	EntityID string `json:"entityId,omitempty"`
	ObjectID string `json:"objectId,omitempty"`
	Name     string `json:"name,omitempty"`
}

type IntentResult struct {
	InputMode       PlayerInputMode `json:"inputMode"`
	TurnTerminating bool            `json:"turnTerminating"`
	InWorld         bool            `json:"inWorld"`

	BasicAction BasicAction `json:"basicAction"`
	DNDAction   *DNDAction  `json:"dndAction,omitempty"`

	ProposedCheck *ProposedCheck `json:"proposedCheck,omitempty"`
	ProposedSave  *ProposedSave  `json:"proposedSave,omitempty"`

	Targets          []IntentTarget `json:"targets"`
	RequiresClarify  bool           `json:"requiresClarify"`
	ClarifyQuestion  string         `json:"clarifyingQuestion,omitempty"`

	Confidence float64 `json:"confidence"`
	Rationale  string  `json:"rationale"`
}

type ProposedSave struct {
	Ability    string `json:"ability"`
	DC         int    `json:"dc,omitempty"`
	Difficulty string `json:"difficulty"`
	Rationale  string `json:"rationale"`
}

var validBasicActions = map[BasicAction]bool{
	BasicActionNone: true, BasicActionTalk: true, BasicActionMove: true,
	BasicActionInspect: true, BasicActionUseObject: true, BasicActionAttack: true,
	BasicActionDefend: true, BasicActionHide: true, BasicActionSneak: true,
	BasicActionCast: true, BasicActionHelp: true, BasicActionWait: true,
	BasicActionSearch: true, BasicActionTravel: true, BasicActionAskDM: true,
}

var validDNDActions = map[DNDAction]bool{
	DNDActionAttack: true, DNDActionCastSpell: true, DNDActionDash: true,
	DNDActionDisengage: true, DNDActionDodge: true, DNDActionHelp: true,
	DNDActionHide: true, DNDActionReady: true, DNDActionSearch: true,
	DNDActionUseObject: true, DNDActionGrapple: true, DNDActionShove: true,
	DNDActionImprovise: true,
}

var validAbilities = map[Ability]bool{
	AbilityStrength: true, AbilityDexterity: true, AbilityConstitution: true,
	AbilityIntelligence: true, AbilityWisdom: true, AbilityCharisma: true,
}

var validSkills = map[SkillName]bool{
	SkillAcrobatics: true, SkillAnimalHandling: true, SkillArcana: true,
	SkillAthletics: true, SkillDeception: true, SkillHistory: true,
	SkillInsight: true, SkillIntimidation: true, SkillInvestigation: true,
	SkillMedicine: true, SkillNature: true, SkillPerception: true,
	SkillPerformance: true, SkillPersuasion: true, SkillReligion: true,
	SkillSleightOfHand: true, SkillStealth: true, SkillSurvival: true,
}

func IsValidBasicAction(a BasicAction) bool { return validBasicActions[a] }
func IsValidDNDAction(a DNDAction) bool      { return validDNDActions[a] }
func IsValidAbility(a Ability) bool           { return validAbilities[a] }
func IsValidSkill(s SkillName) bool           { return validSkills[s] }

type AdjudicationPlan struct {
	ActionPossible     bool               `json:"actionPossible"`
	ReasonIfImpossible string             `json:"reasonIfImpossible,omitempty"`
	Resolution         ResolutionType     `json:"resolution"`
	Check              *CheckRequirement  `json:"check,omitempty"`
	Consequences       Consequences       `json:"consequences"`
	StateChanges       []StateChange      `json:"stateChangesPreview"`
	ContractDeviation  *ContractDeviation `json:"contractDeviation,omitempty"`
}

func (a *AdjudicationPlan) RequiresRoll() bool {
	return a.Resolution == ResolutionAbilityCheck ||
		a.Resolution == ResolutionAttackRoll ||
		a.Resolution == ResolutionSavingThrow ||
		a.Resolution == ResolutionContest
}

// RollFormula is the d20 roll for the plan's check, honoring advantage
// (keep highest of 2) and disadvantage (keep lowest of 2).
func (a *AdjudicationPlan) RollFormula() string {
	if a.Check == nil {
		return ""
	}
	switch a.Check.AdvantageState {
	case "advantage":
		return "2d20kh1"
	case "disadvantage":
		return "2d20kl1"
	}
	return "1d20"
}

type ResolutionType string

const (
	ResolutionAutomaticSuccess ResolutionType = "automatic_success"
	ResolutionAutomaticFailure ResolutionType = "automatic_failure"
	ResolutionAbilityCheck     ResolutionType = "ability_check"
	ResolutionAttackRoll       ResolutionType = "attack_roll"
	ResolutionSavingThrow      ResolutionType = "saving_throw"
	ResolutionContest          ResolutionType = "contest"
	ResolutionConversationOnly ResolutionType = "conversation_only"
)

type CheckRequirement struct {
	Ability        string `json:"ability"`
	Skill          string `json:"skill,omitempty"`
	DC             int    `json:"dc,omitempty"`
	AdvantageState string `json:"advantageState"`
	Reason         string `json:"reason"`
}

type Consequences struct {
	OnSuccess []string `json:"onSuccess"`
	OnFailure []string `json:"onFailure"`
	OnMixed   []string `json:"onMixed,omitempty"`
}

type StateChange struct {
	Type        string `json:"type"`
	TargetID    string `json:"targetId"`
	Field       string `json:"field"`
	OldValue    any    `json:"oldValue,omitempty"`
	NewValue    any    `json:"newValue"`
	Description string `json:"description"`
}

type NarrationOutput struct {
	Messages     []GameMessage    `json:"messages"`
	JournalEntry string           `json:"journalEntry"`
	OpenLoops    []OpenLoopUpdate `json:"openLoopUpdates"`
}

type OpenLoopUpdate struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
