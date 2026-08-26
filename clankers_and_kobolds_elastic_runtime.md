# Clankers and Kobolds — Elastic Runtime, DM Conversation, and Product Guidance

## Purpose

This document extends the initial **Referee Loop / AI-DM MVP** specification.

The MVP proved the central idea: an LLM can be an excellent narrator, NPC performer, and soft adjudication assistant when surrounded by explicit state, rules, dice, memory, and validation. The next design challenge is making the game feel less “on rails” without letting the LLM dissolve the world into unstructured improv.

This document covers:

- Elastic adventure expansion
- Procedural DM tool access
- First-class “More Information” interactions
- Turn-terminating vs non-turn-terminating player input
- Intent classification using constrained D&D-style action/check categories
- Clue and skill-check failure design
- Brand and UI guidance for a dense, roguelike-adjacent product

The core design mantra remains:

> The player should never feel like they hit an invisible wall.  
> The model should never be allowed to silently move the wall.

---

## 1. Big Design Principle: Responsive Continuity

The goal is not “infinite generated content.” Infinite generated content is cheap.

The goal is **responsive continuity**:

> The world bends toward what the player cares about, but it does not dissolve into whatever the model thought sounded cool next.

A human DM is not actually unconstrained. A good human DM maintains the current scene, the real physical/narrative state, what NPCs want, what factions are doing, what secrets are true, what threats are moving, what the genre/tone is, what would break continuity, and what would be fun to follow now.

The magic of a human DM is not that there are no rails. It is that the DM can lay new track under the train while it is moving.

This system should do the same.

---

## 2. Procedural Tool Access for the DM Model

The DM model should have access to procedural tools, but only through constrained proposal contracts.

The model may propose.  
The engine validates.  
The state layer commits.  
The narrator renders.

### 2.1 Proposal Tools

The DM/planner model may request new content through proposal-style tools:

```text
propose_scene()
propose_npc()
propose_location()
propose_hook()
propose_encounter()
propose_clue()
propose_complication()
propose_faction_clock()
propose_object()
propose_affordances()
canonize_detail()
```

These are not direct mutation tools. They produce drafts.

### 2.2 Avoid Direct Mutation Tools

Avoid giving the DM model tools like:

```text
create_scene()
create_npc()
kill_character()
award_magic_item()
reveal_secret()
teleport_entity()
rewrite_canon()
```

The model should not directly mutate authoritative game state.

### 2.3 The Best Rule

> Procedural tools may expand the world, but they may not contradict the world.

The DM model can grow a throwaway NPC into an important character. It cannot silently rewrite the villain’s identity, invalidate established geography, or reveal hidden facts before they have been earned.

---

## 3. Off-Rails Detection

The runtime should detect when the player is pulling away from prepared scenario content.

Examples:

- Player tries to go somewhere without a defined exit
- Player asks about an NPC with no backstory
- Player follows a throwaway clue
- Player ignores the main objective
- Player investigates background flavor
- Player returns to a previous location and asks what changed
- Player tries to solve a problem with an unplanned method

Internally:

```go
type BoundaryStatus string

const (
    BoundaryKnown       BoundaryStatus = "known"
    BoundaryExpandable BoundaryStatus = "expandable"
    BoundaryBlocked    BoundaryStatus = "blocked"
)
```

Most unsupported player intent should be treated as `BoundaryExpandable`, not `BoundaryBlocked`.

Invisible walls should be reserved for genre violations, physics violations, safety constraints, strong continuity violations, player requests that would trivialize established stakes, or player requests that contradict hard canon.

---

## 4. Procedural Expansion Loop

The turn orchestrator should include an expansion branch:

```text
1. Player submits input
2. Intent parser classifies the request
3. Engine checks current scenario boundaries
4. If request fits known content:
   - resolve normally
5. If request exceeds known content:
   - classify as off-rails / expandable
   - request procedural proposal from DM planner
   - validate proposal against campaign state
   - commit accepted scene/NPC/object/hook/clue
   - narrate transition
```

This gives the player freedom while preserving continuity.

---

## 5. Procedural Contracts

### 5.1 Procedural Request

```go
type ProceduralRequest struct {
    CampaignID      string          `json:"campaignId"`
    SceneID         string          `json:"sceneId"`
    Reason          string          `json:"reason"`
    PlayerIntent    string          `json:"playerIntent"`
    CurrentTone     ToneProfile     `json:"currentTone"`
    OpenLoops       []OpenLoop      `json:"openLoops"`
    KnownFacts      []string        `json:"knownFacts"`
    HiddenFacts     []HiddenFact    `json:"hiddenFacts"`
    AvailableSeeds  []ExpansionSeed `json:"availableSeeds"`
    Constraints     []string        `json:"constraints"`
    ForbiddenMoves  []string        `json:"forbiddenMoves"`
}
```

Example request reason:

```text
The player has ignored the chapel stairs and decided to follow the frightened mule driver back toward town. The current adventure has no prepared town scene, but an expansion seed exists for the mule driver’s smuggling debt.
```

### 5.2 Procedural Proposal

The model returns a draft, not committed state.

```go
type ProceduralProposal struct {
    Kind        string            `json:"kind"` // scene, npc, hook, clue, encounter, object
    Summary     string            `json:"summary"`
    Rationale   string            `json:"rationale"`

    NewScene    *SceneDraft       `json:"newScene,omitempty"`
    NewNPCs     []NPCDraft        `json:"newNpcs,omitempty"`
    NewObjects  []ObjectDraft     `json:"newObjects,omitempty"`
    NewHooks    []HookDraft       `json:"newHooks,omitempty"`
    NewClues    []ClueDraft       `json:"newClues,omitempty"`

    StateEvents []StateEventDraft `json:"stateEvents,omitempty"`
    RiskFlags   []string          `json:"riskFlags,omitempty"`
}
```

### 5.3 Validation Rules

The validator should check:

- Does this contradict known facts?
- Does this reveal hidden facts too early?
- Does this create an overpowered reward?
- Does this bypass the core conflict too cheaply?
- Does this introduce too many new proper nouns?
- Does this preserve current tone?
- Does this connect to at least one open loop or expansion seed?
- Does this create a playable next action?
- Does this respect existing geography and scene state?
- Does this preserve NPC disposition and motives?
- Does this avoid making every throwaway NPC secretly special?

The last point matters. Not every crow is a god. Not every beggar is a prince. Not every ring is the One Ring.

The world should feel responsive, not desperate to impress.

---

## 6. Adventure Design: Prepared Content Plus Elastic Seams

Adventure content should have three layers.

### 6.1 Canon

Hard truth.

```text
The saint is not buried in the tomb.
The black wax seal belongs to the Grave-Salt Smugglers.
Sister Halven knows the prayer but is afraid to say it.
The mule driver once worked for the smugglers.
```

### 6.2 Prepared Content

Rooms, NPCs, encounters, objects, clocks.

```text
Ruined Chapel
Crypt Stairs
Flooded Reliquary
Bone Hall
Sealed Tomb
Sister Halven
Crypt Ghoul
Black Wax Seal
```

### 6.3 Elastic Content

Prepared expansion seams that the DM can grow if the player engages sideways.

```text
Nearby village
Mule driver’s debt
Smuggler safehouse
Old battlefield
Pilgrim road shrine
Strange merchant
Bandit widow
Priestess’s missing brother
```

Most AI tools have elastic content but no canon. Most traditional modules have canon and prepared content but weak elasticity. Clankers and Kobolds should combine all three.

---

## 7. Expansion Seeds

The adventure builder should support expansion seeds.

```go
type ExpansionSeed struct {
    ID          string   `json:"id"`
    Kind        string   `json:"kind"` // npc_backstory, nearby_location, faction_response, rumor, side_quest
    Trigger     string   `json:"trigger"`
    ConnectsTo  []string `json:"connectsTo"` // clue IDs, faction IDs, open loop IDs
    Tone        string   `json:"tone"`
    Constraints []string `json:"constraints"`
}
```

Example:

```json
{
  "id": "seed_mule_driver_past",
  "kind": "npc_backstory",
  "trigger": "player befriends, questions, protects, or follows the mule driver",
  "connectsTo": ["faction_grave_salt_smugglers", "clue_black_wax"],
  "tone": "sad, suspicious, grounded",
  "constraints": [
    "Do not make him secretly royal",
    "Do not reveal the tomb's true occupant",
    "Tie his fear to the old road, not the chapel directly"
  ]
}
```

Expansion seeds are the difference between “the AI made something up” and “the world flexed in a coherent direction.”

---

## 8. Prep Cards

After a turn, the runtime can prepare small expansion cards based on what the player seems interested in.

```go
type PrepCard struct {
    ID         string   `json:"id"`
    Title      string   `json:"title"`
    UseWhen    string   `json:"useWhen"`
    Summary    string   `json:"summary"`
    ConnectsTo []string `json:"connectsTo"`
}
```

Example:

```text
Card: The Mule Driver’s Debt

Use when:
The player questions, follows, protects, or befriends Orren.

Summary:
Orren once carried sealed crates for the Grave-Salt Smugglers and recognized the black wax mark in the chapel.

Connects to:
black wax clue, smuggler faction, road shrine.
```

This is “improvisation from prepared jazz charts.”

---

## 9. Player Interest Tracking

The system should track what the player cares about.

```go
type InterestSignal struct {
    TargetType string  `json:"targetType"` // npc, clue, location, faction, object
    TargetID   string  `json:"targetId"`
    Strength   float64 `json:"strength"`
    Reason     string  `json:"reason"`
}
```

If the player repeatedly engages with a mule driver, the mule driver’s interest score rises.

The procedural planner should bias toward:

```text
Make the mule driver relevant.
Connect him to an existing open loop.
Do not punish the player for caring about the “wrong” thing.
```

This supports one of the great joys of tabletop play:

> The throwaway NPC becomes beloved, and now the DM finds a way to make that matter.

---

## 10. Canonization

LLM narration often creates incidental details:

```text
A crow watches from the chapel roof.
A blue ribbon hangs from the branch.
The innkeeper’s hand trembles when she mentions the old road.
```

Some are atmosphere. Some become important because the player engages with them.

The engine needs a canonization step.

```go
type CanonizationRequest struct {
    ObservedDetail string `json:"observedDetail"`
    PlayerAction   string `json:"playerAction"`
    CurrentSceneID string `json:"currentSceneId"`
}

type CanonizationDecision struct {
    Canonize    bool              `json:"canonize"`
    Kind        string            `json:"kind"` // entity, object, clue, atmosphere
    Reason      string            `json:"reason"`
    StateEvents []StateEventDraft `json:"stateEvents"`
}
```

Example:

```text
Narrator color:
A crow watches from the chapel roof.

Player:
I cast Speak with Animals and talk to the crow.

Canonization decision:
Canonize the crow as an entity. It is not secretly magical, but it saw two men enter the chapel before sunrise.
```

This prevents incidental prose from accidentally becoming binding canon without control, and prevents important emergent details from vanishing because they were “just flavor.”

---

## 11. “More Information” as a First-Class Interaction

The MVP added a side-panel “More Information” field. This should become a first-class citizen.

The player needs a way to ask clarifying questions, inspect the scene, or negotiate possible mechanics without terminating the turn.

At a human table, this exchange is natural:

```text
Player:
I want to look closer at the ring.

DM:
It is a beautiful ring with a topaz inset. You can tell it is expensive at a glance, but learning more would probably require an Investigation check or a Lore check.
```

This is not the player taking a turn. It is the player understanding the table state.

AI-DM systems often gate this badly. They treat every input as a turn, which makes normal table conversation feel expensive, risky, or weird.

### 11.1 Input Modes

The player should have at least three distinct input modes:

```text
Say
Act
Ask / More Information
```

Possible UI labels:

- `Say`
- `Act`
- `Ask the DM`

or:

- `Say`
- `Do`
- `Clarify`

or:

- `Say`
- `Act`
- `More Info`

The exact label can be productized later. Architecturally, this is a separate mode.

### 11.2 Turn-Terminating vs Non-Turn-Terminating

```go
type PlayerInputMode string

const (
    InputSay   PlayerInputMode = "say"
    InputAct   PlayerInputMode = "act"
    InputAskDM PlayerInputMode = "ask_dm"
)
```

| Input type | Terminates turn? | Advances combat? | Mutates world? | Typical use |
|---|---:|---:|---:|---|
| Say | Yes, usually | Yes in combat | May affect NPC disposition | Speak in-world |
| Act | Yes | Yes in combat | Yes | Do something in-world |
| Ask / More Info | No | No | Usually no | Clarify, inspect lightly, ask what is obvious, ask possible mechanics |

`Ask / More Info` keeps the world paused.

The player can ask:

```text
What can I tell about the ring at a glance?
Would jumping the gap be Athletics or Acrobatics?
How far away is the ghoul?
Can I reach the altar this turn?
Do I know anything about the black wax symbol?
Would this be a hard check?
```

The DM can answer without consuming the player’s action.

---

## 12. More Info Can Produce a Soft Contract

If the DM says:

```text
That would be a hard Investigation check.
```

Then the adjudicator should respect that if the player proceeds.

It should not silently become:

```text
Actually, very hard History check.
```

At most, the system can revise transparently:

```text
You know, thinking about it, this is less about history and more about close physical inspection. It should probably be a very hard Investigation check rather than a hard History check. Do you still want to try?
```

This is table trust.

### 12.1 DM Contract Object

```go
type DMContract struct {
    ID           string          `json:"id"`
    Scope        string          `json:"scope"` // scene, object, entity, action
    ExpiresOn    string          `json:"expiresOn"` // next_turn, scene_change, manual
    PlayerPrompt string          `json:"playerPrompt"`
    DMResponse   string          `json:"dmResponse"`

    ProposedChecks []ProposedCheck `json:"proposedChecks"`
    Constraints    []string        `json:"constraints"`
    Caveats        []string        `json:"caveats"`
}

type ProposedCheck struct {
    Ability    string `json:"ability"`
    Skill      string `json:"skill,omitempty"`
    DC         int    `json:"dc,omitempty"`
    Difficulty string `json:"difficulty"` // easy, moderate, hard, very_hard
    Rationale  string `json:"rationale"`
}
```

Example:

```json
{
  "id": "contract_ring_inspection_001",
  "scope": "object:ring_topaz_001",
  "expiresOn": "scene_change",
  "playerPrompt": "What can I tell about the ring?",
  "dmResponse": "It is a beautiful ring with a topaz inset. You can tell it is expensive, but learning more would require a hard Investigation check or a moderate Lore check.",
  "proposedChecks": [
    {
      "ability": "Intelligence",
      "skill": "Investigation",
      "difficulty": "hard",
      "dc": 18,
      "rationale": "Close physical inspection of craftsmanship, hidden marks, and wear."
    },
    {
      "ability": "Intelligence",
      "skill": "Lore",
      "difficulty": "moderate",
      "dc": 15,
      "rationale": "Recognizing the ring's cultural or historical style."
    }
  ],
  "constraints": [
    "If the player immediately attempts to identify the ring, prefer one of these checks.",
    "Do not change to a different skill unless new player approach justifies it.",
    "If revising, explain the revision and ask whether the player still wants to proceed."
  ],
  "caveats": [
    "Magical properties, if any, may require a spell or later identification."
  ]
}
```

### 12.2 Contract Consumption

When the player later submits an Act:

```text
I inspect the ring for hidden marks.
```

The intent/adjudication layer should retrieve applicable active contracts.

```go
type ContractMatch struct {
    ContractID string  `json:"contractId"`
    Confidence float64 `json:"confidence"`
    Reason     string  `json:"reason"`
}
```

If confidence is high, the adjudicator should use the proposed check unless the player’s action materially differs.

### 12.3 Contract Violation Handling

If the adjudicator wants to deviate:

```go
type ContractDeviation struct {
    ContractID      string `json:"contractId"`
    Original        string `json:"original"`
    ProposedChange  string `json:"proposedChange"`
    Reason          string `json:"reason"`
    RequiresConsent bool   `json:"requiresConsent"`
}
```

Example response:

```text
DM:
I originally said this would be a hard Investigation check. Since you are asking whether the ring belongs to a specific noble house rather than physically inspecting it, this is probably a moderate Lore check instead. Do you want to do that?
```

This creates a much more human-feeling table.

---

## 13. Ask / More Info Inquiry Types

More Information should have its own resolution types.

```go
type DMInquiryType string

const (
    InquiryClarifyScene     DMInquiryType = "clarify_scene"
    InquiryClarifyMechanic  DMInquiryType = "clarify_mechanic"
    InquiryClarifyPosition  DMInquiryType = "clarify_position"
    InquiryInspectAtAGlance DMInquiryType = "inspect_at_glance"
    InquiryAskPossibility   DMInquiryType = "ask_possibility"
    InquiryAskRisk          DMInquiryType = "ask_risk"
    InquiryAskRule          DMInquiryType = "ask_rule"
)
```

| Player asks | Inquiry type | Should world advance? |
|---|---|---:|
| “How far away is the ghoul?” | clarify_position | No |
| “Can I reach the altar this turn?” | clarify_mechanic | No |
| “What do I notice about the ring?” | inspect_at_glance | No, unless deep inspection |
| “Would jumping the gap be dangerous?” | ask_risk | No |
| “Would that be Athletics or Acrobatics?” | ask_rule | No |
| “Can I tell if he’s lying?” | maybe Act, maybe Ask | Depends |

The system should distinguish “what is obvious at a glance?” from “I actively search.”

At-a-glance information should often be free. Deep inspection under pressure may require an Act.

---

## 14. Skill Checks and Clue Gating

A major adventure design rule:

> Never gate the only path forward behind a failed skill check.

At a human table, this is usually handled through judgment: fail-forward, partial success, alternate clues, escalating costs, time pressure, NPC intervention, obvious clues, “you find the clue, but trigger danger,” or “you miss the meaning, but notice the consequence.”

The engine should formalize this.

### 14.1 Clue Discovery Modes

```go
type DiscoveryMode string

const (
    DiscoveryAutomatic    DiscoveryMode = "automatic"
    DiscoveryOnInspection DiscoveryMode = "on_inspection"
    DiscoveryOnCheck      DiscoveryMode = "on_check"
    DiscoveryFailForward  DiscoveryMode = "fail_forward"
    DiscoveryOptional     DiscoveryMode = "optional"
)
```

### 14.2 Clue Model

```go
type Clue struct {
    ID             string        `json:"id"`
    Description    string        `json:"description"`
    RevealsFactID  string        `json:"revealsFactId"`
    Importance     string        `json:"importance"` // critical, useful, optional
    DiscoveryMode  DiscoveryMode `json:"discoveryMode"`
    PrimaryMethod  string        `json:"primaryMethod"`
    BackupMethods  []string      `json:"backupMethods"`
    FailureOutcome string        `json:"failureOutcome"`
}
```

### 14.3 Critical Clues

Critical clues should not vanish on a failed roll.

Instead, failure changes cost, time, danger, completeness, framing, who notices the player, what clock advances, or whether the player misreads part of the context.

Bad:

```text
Investigation failed. You see nothing.
```

Better:

```text
You still notice the scratches; they are too obvious to miss. But while you are studying them, something below hears you. Advance the Crypt Thing clock by 1.
```

Best:

```text
You find the scratches, but misjudge their age. They are fresh, not ancient. That misunderstanding may matter later unless corrected.
```

---

## 15. Resolution Modes Beyond “Roll Skill Check”

The adjudicator should have more tools than pass/fail skill checks.

```go
type ResolutionMode string

const (
    ResolutionAutomaticSuccess         ResolutionMode = "automatic_success"
    ResolutionAutomaticSuccessWithCost ResolutionMode = "automatic_success_with_cost"
    ResolutionSuccessAtCost            ResolutionMode = "success_at_cost"
    ResolutionPartialSuccess           ResolutionMode = "partial_success"
    ResolutionFailForward              ResolutionMode = "fail_forward"
    ResolutionHardFailure              ResolutionMode = "hard_failure"
    ResolutionBlocked                  ResolutionMode = "blocked"
    ResolutionRequiresResource         ResolutionMode = "requires_resource"
    ResolutionRequiresChoice           ResolutionMode = "requires_choice"
    ResolutionRequiresTime             ResolutionMode = "requires_time"
    ResolutionRequiresHelp             ResolutionMode = "requires_help"
    ResolutionRequiresTool             ResolutionMode = "requires_tool"
    ResolutionRequiresRoll             ResolutionMode = "requires_roll"
)
```

Examples:

- Obvious action, no pressure: `automatic_success`
- Obvious action, but time pressure: `requires_choice`
- Failed check on important clue: `fail_forward`
- Impossible action: `blocked`

This makes the AI DM feel less robotic and more like a human referee.

---

## 16. Intent Model: Constrained D&D-Style Choices

The intent model should be constrained.

Do not let it freely invent arbitrary action categories. Give it an allowed vocabulary.

For D&D-like play, the intent model should classify into:

1. Basic action type
2. Possible D&D action category
3. Possible ability check
4. Possible skill check
5. Possible saving throw
6. Whether the input is in-world, table-talk, or DM inquiry
7. Whether the input terminates the turn

### 16.1 Core Intent Contract

```go
type IntentResult struct {
    InputMode          PlayerInputMode `json:"inputMode"`
    TurnTerminating    bool            `json:"turnTerminating"`
    InWorld            bool            `json:"inWorld"`

    BasicAction        BasicAction     `json:"basicAction"`
    DNDAction          *DNDAction      `json:"dndAction,omitempty"`

    ProposedCheck      *ProposedCheck  `json:"proposedCheck,omitempty"`
    ProposedSave       *ProposedSave   `json:"proposedSave,omitempty"`

    Targets            []IntentTarget  `json:"targets"`
    RequiresClarify    bool            `json:"requiresClarify"`
    ClarifyingQuestion string          `json:"clarifyingQuestion,omitempty"`

    Confidence         float64         `json:"confidence"`
    Rationale          string          `json:"rationale"`
}
```

### 16.2 Basic Action Vocabulary

```go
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
```

### 16.3 D&D 5e Combat Action Vocabulary

For D&D-like scenarios, constrain combat actions to known categories:

```go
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
```

`Improvise` is important. It allows player creativity while still admitting: “This is not one of the standard buttons; adjudicate it.”

### 16.4 Ability Vocabulary

```go
type Ability string

const (
    Strength     Ability = "strength"
    Dexterity    Ability = "dexterity"
    Constitution Ability = "constitution"
    Intelligence Ability = "intelligence"
    Wisdom       Ability = "wisdom"
    Charisma     Ability = "charisma"
)
```

### 16.5 Skill Vocabulary

```go
type Skill string

const (
    Acrobatics     Skill = "acrobatics"
    AnimalHandling Skill = "animal_handling"
    Arcana         Skill = "arcana"
    Athletics      Skill = "athletics"
    Deception      Skill = "deception"
    History        Skill = "history"
    Insight        Skill = "insight"
    Intimidation   Skill = "intimidation"
    Investigation  Skill = "investigation"
    Medicine       Skill = "medicine"
    Nature         Skill = "nature"
    Perception     Skill = "perception"
    Performance    Skill = "performance"
    Persuasion     Skill = "persuasion"
    Religion       Skill = "religion"
    SleightOfHand  Skill = "sleight_of_hand"
    Stealth        Skill = "stealth"
    Survival       Skill = "survival"
)
```

Constrained choice eliminates weirdness.

Bad unrestricted classifier:

```text
Action type: "Emotionally probe the symbolic resonance of the doorway."
```

Better constrained classifier:

```json
{
  "basicAction": "inspect",
  "proposedCheck": {
    "ability": "intelligence",
    "skill": "investigation",
    "difficulty": "moderate",
    "rationale": "The player is closely examining a physical object for details."
  }
}
```

The model can still explain nuance in `rationale`, but the engine receives known types.

---

## 17. Say, Act, Ask: Recommended Input Semantics

### Say

Used for in-character speech.

- Usually turn-terminating
- May affect NPC disposition
- May trigger social checks
- May be combined with Act
- In combat, consumes or accompanies turn depending on table contract

### Act

Used for in-world action.

- Turn-terminating
- Mutates state
- May trigger checks, rolls, or combat actions
- In combat, consumes action unless classified otherwise

### Ask / More Info

Used for table conversation with the DM.

- Non-turn-terminating
- Does not advance combat
- Usually does not mutate world state
- May produce active DM contracts
- May clarify possible checks, risks, distance, visibility, obvious facts, or rules

### Combined Input

A player may submit Say + Act together:

```text
Say:
"Nobody has to die here."

Act:
I lower my sword but step between the bandit and the boy.
```

That terminates the turn because Act is present.

A player may submit Ask alone:

```text
Ask:
Can I reach the altar before the ghoul catches me?
```

That does not terminate the turn.

---

## 18. Product UI Guidance

The current UI is plain and dense. That may actually be a strength.

The product does not need to become a heavy illustrated AI adventure site. Procedural image generation can be impressive, but it can also create noise, cost, latency, tonal inconsistency, and a sense that the product is trying too hard.

The best visual direction may be:

> Dense, readable, atmospheric, tactical, slightly old-school, but not ugly.

Think roguelike clarity, TTRPG character sheet utility, terminal-adjacent density, modern devtool information design, and subtle fantasy flavor.

### 18.1 Product Personality

Clankers and Kobolds should feel like:

```text
A clever little brass-and-goblin tabletop machine that runs fair adventures.
```

Not:

```text
A cinematic AI fantasy slot machine.
```

### 18.2 Brand Attributes

| Attribute | Direction |
|---|---|
| Trustworthy | Dice are visible. State is visible. The table is fair. |
| Playful | Kobolds, clanking machinery, weird little adventure contraptions. |
| Dense | Serious players can see the state of the table. |
| Fast | Minimal waiting, minimal animation, low ceremony. |
| Tactical | Position, entities, objects, and consequences are clear. |
| Imaginative | The narrator gives flavor, but the UI does not drown the player. |
| Systemic | The product feels like a game engine, not just a chat wrapper. |

### 18.3 Visual Style

Recommended:

- Dark mode first
- High-contrast text
- Compact panels
- Clear borders
- Small glyphs/icons
- Subtle brass/copper accent
- Muted fantasy colors
- Monospace or semi-monospace for logs/state/debug
- Serif or readable humanist font for narration, if desired
- Minimal motion

Avoid:

- AI-generated splash art everywhere
- Huge cinematic panels that push state off-screen
- Overly ornate fantasy UI
- Excessive parchment textures
- Random images that contradict the text
- Mobile-game reward animations
- “Chatbot in a wizard hat” vibes

### 18.4 Information Hierarchy

The product should clearly separate:

1. **Authoritative State**
   - Scene panel
   - Character panel
   - Entities
   - Objects
   - Exits
   - Conditions

2. **Conversation / Performance**
   - Narrator
   - NPCs
   - DM
   - Dice
   - Rules notes

3. **Player Controls**
   - Say
   - Act
   - Ask / More Info
   - Submit
   - Optional suggested affordances

4. **Debug / Transparency**
   - Rolls
   - DCs when visible
   - State events
   - Active contracts
   - Clocks, if visible or dev mode

### 18.5 Suggested Layout

```text
┌────────────────────────────────────────────────────────────┐
│ Clankers and Kobolds              Chapel Under Blackpine   │
├───────────────────────┬────────────────────────────────────┤
│ SCENE                 │ TABLE LOG                          │
│ You are in...         │ Narrator / NPC / Dice / DM          │
│                       │                                    │
│ ENTITIES              │                                    │
│ Allies / NPCs / Foes  │                                    │
│                       │                                    │
│ OBJECTS & EXITS       │                                    │
├───────────────────────┼────────────────────────────────────┤
│ CHARACTER             │ SAY                                │
│ HP / AC / Equipment   │ [______________________________]   │
│ Conditions            │ ACT                                │
│                       │ [______________________________]   │
│                       │ ASK THE DM                         │
│                       │ [______________________________]   │
│                       │ [Submit Turn] [Ask]                │
└───────────────────────┴────────────────────────────────────┘
```

### 18.6 Ask / More Info UI

Ask should not be hidden in a side panel if it is semantically first-class.

Possible UI:

```text
[ Say ] [ Act ] [ Ask DM ]
```

or three stacked fields:

```text
Say something in character...
Do something in the world...
Ask the DM a clarifying question...
```

Buttons:

```text
Ask DM
Submit Turn
```

If only Ask has content, primary action should be `Ask DM`.

If Say or Act has content, primary action should be `Submit Turn`.

### 18.7 Active Contract Display

When a DM contract exists, show it subtly.

```text
DM Guidance
Ring inspection:
- Hard Investigation
- Moderate Lore
- Expires when you leave the scene
```

Do not overdo it. This is not a legal document UI. But the player should be able to see what the DM has already told them.

### 18.8 Images

Use images sparingly.

Good uses:

- Adventure cover image
- NPC portrait generated at creation time
- Location mood card
- Item card for important objects
- Optional scene illustration after major scene transition

Avoid:

- Generating an image for every turn
- Blocking gameplay on image generation
- Letting images imply state not present in the engine
- Letting image content override text/state
- Changing NPC appearance repeatedly

Rule:

> Images are flavor. State is truth.

If an image shows three doors but the scene state has two exits, the image is wrong. The UI should not create that problem casually.

### 18.9 Roguelike Influence

The product can borrow from roguelikes:

- Compact state
- Clear consequences
- Logs
- Sparse but evocative presentation
- Player imagination doing part of the rendering
- Durable procedural systems
- Fast iteration
- Dangerous choices

But it should add TTRPG qualities roguelikes usually lack:

- Freeform speech
- Flexible action
- NPC improvisation
- Player-driven hooks
- Persistent narrative memory
- Rules-aware negotiation with the DM
- Elastic adventure response

The product sits between:

```text
Old-school roguelike autonomy
+
Tabletop narrative responsiveness
```

That is a strong identity.

---

## 19. Brand Guidance

### 19.1 Name

Recommended product name:

```text
Clankers and Kobolds
```

Keep the C.

`Klankers and Kobolds` has symmetry, but `Clankers and Kobolds` has better mouthfeel, clearer spelling, and a stronger machine/fantasy connotation.

### 19.2 Internal Architecture Name

```text
Referee Loop
```

Use this for engineering docs.

### 19.3 Possible Taglines

```text
Not a chatbot in a wizard hat.
```

```text
Real dice. Persistent worlds. Mischievous machinery.
```

```text
An AI-native tabletop engine where the narrator behaves and the dice are real.
```

```text
A fair little adventure machine for solo tabletop play.
```

```text
Where clanking machinery meets kobold mischief.
```

### 19.4 Positioning

Clankers and Kobolds is not primarily an AI story generator.

It is:

```text
A structured, AI-native tabletop runtime for solo and small-group roleplaying.
```

Or more casually:

```text
A game engine that lets an AI narrate without letting it cheat.
```

### 19.5 Voice

The product voice should be clever, warm, slightly mischievous, mechanically honest, not overly whimsical, not corporate, not “AI magic,” and not purple-prose fantasy all the time.

Example product copy:

```text
Clankers and Kobolds gives you an always-available game master with visible dice, persistent scenes, and enough goblin machinery to keep the narrator honest.
```

---

## 20. Updated Runtime Input Model

```go
type SubmitInputRequest struct {
    CampaignID  string          `json:"campaignId"`
    CharacterID string          `json:"characterId"`
    SceneID     string          `json:"sceneId"`

    Say         string          `json:"say,omitempty"`
    Act         string          `json:"act,omitempty"`
    Ask         string          `json:"ask,omitempty"`

    Mode        PlayerInputMode `json:"mode"`
}
```

Recommended clean endpoint split:

```text
POST /api/turns
POST /api/dm-inquiries
```

Use `POST /api/turns` for Say/Act turn-terminating submissions. Use `POST /api/dm-inquiries` for Ask/More Info non-turn submissions.

### 20.1 Turn Endpoint

```go
type SubmitTurnRequest struct {
    CampaignID  string `json:"campaignId"`
    CharacterID string `json:"characterId"`
    SceneID     string `json:"sceneId"`
    Say         string `json:"say,omitempty"`
    Act         string `json:"act,omitempty"`
}
```

### 20.2 DM Inquiry Endpoint

```go
type SubmitDMInquiryRequest struct {
    CampaignID  string `json:"campaignId"`
    CharacterID string `json:"characterId"`
    SceneID     string `json:"sceneId"`
    Question    string `json:"question"`
}
```

### 20.3 DM Inquiry Response

```go
type SubmitDMInquiryResponse struct {
    InquiryID        string        `json:"inquiryId"`
    Messages         []GameMessage `json:"messages"`
    Contracts        []DMContract  `json:"contracts"`
    SuggestedActions []Suggestion  `json:"suggestedActions,omitempty"`
}
```

This separates “asking the DM” from “acting in the world.”

---

## 21. Updated Turn Orchestrator with Contracts

```text
1. Receive Say/Act turn
2. Load campaign, character, scene, entities, objects
3. Load active DM contracts
4. Parse intent using constrained vocabulary
5. Match intent against active contracts
6. Check whether action fits known content
7. If expandable, request procedural proposal
8. Validate procedural proposal
9. Commit any accepted expansion state
10. Adjudicate action
11. If contract deviation is needed, pause and ask for confirmation
12. Roll dice if needed
13. Resolve outcome
14. Mutate state
15. Generate narration/NPC responses
16. Update memory, interest signals, prep cards
17. Return updated state and messages
```

---

## 22. DM Inquiry Orchestrator

```text
1. Receive Ask / More Info question
2. Load campaign, character, scene, entities, visible objects, relevant hidden facts
3. Classify inquiry type
4. Determine whether answer is:
   - obvious at a glance
   - rules/mechanics clarification
   - risk preview
   - possible action preview
   - requires an actual turn/action
5. Answer without advancing time
6. Optionally create DM contract
7. Optionally suggest player actions
8. Return answer
```

Important:

> DM inquiry should not advance clocks, consume actions, or mutate the world unless the inquiry itself canonizes a prior incidental detail or the player explicitly performs an action.

Even then, be careful.

---

## 23. Suggested Next MVP Milestones

### Milestone 1: First-Class Ask / More Info

- Add Ask input field or endpoint
- Add non-turn inquiry flow
- Add inquiry classifier
- Add DM contracts
- Display active contracts in UI
- Ensure Ask does not advance combat/time

### Milestone 2: Contract-Aware Adjudication

- Load active contracts during turn resolution
- Match player Act to contract
- Respect proposed checks/DCs
- Require explicit explanation for deviations
- Add tests for contract preservation

### Milestone 3: Constrained Intent Vocabulary

- Add BasicAction enum
- Add DNDAction enum
- Add Ability/Skill/Save enums
- Force intent parser to choose from allowed values
- Add `Improvise` as a legal category
- Add validator for unknown/invalid model output

### Milestone 4: Elastic Adventure Runtime

- Add expansion seeds to adventure builder
- Detect off-rails expandable actions
- Add procedural proposal tools
- Validate proposals before commit
- Commit accepted scenes/NPCs/hooks/clues
- Add player interest tracking

### Milestone 5: Product UI Pass

- Promote Ask/More Info to first-class input
- Separate state from performance
- Add active contract display
- Add dense roguelike-inspired visual treatment
- Add optional adventure/NPC image slots, not per-turn image spam
- Establish dark mode + brass/kobold brand styling

---

## 24. Test Cases

### 24.1 Ask Does Not Consume Turn

Given:

```text
Combat is active.
Ghoul is one zone away.
```

When:

```text
Player asks:
Can I reach the altar before the ghoul catches me?
```

Then:

```text
No combat turn is consumed.
No enemy acts.
No clock advances.
DM explains movement/risk.
```

### 24.2 Ask Produces Contract

When:

```text
Player asks:
What can I tell about the ring?
```

Then:

```text
DM gives at-a-glance information.
DM says deeper knowledge requires hard Investigation or moderate Lore.
System creates active DM contract for ring inspection.
```

### 24.3 Contract Is Respected

Given:

```text
Active contract says ring inspection is hard Investigation or moderate Lore.
```

When:

```text
Player acts:
I inspect the ring for hidden markings.
```

Then:

```text
Adjudicator uses hard Investigation.
Does not silently change to very hard History.
```

### 24.4 Contract Deviation Requires Explanation

Given:

```text
Active contract says jumping the bridge is moderate Athletics or Acrobatics.
```

When:

```text
Player acts:
I jump the bridge while carrying Sister Halven and the iron chest.
```

Then:

```text
Adjudicator may revise difficulty.
DM explains why.
Player may be asked to confirm.
```

### 24.5 Critical Clue Cannot Vanish

Given:

```text
Scratches near altar are a critical clue.
```

When:

```text
Player fails Investigation.
```

Then:

```text
Player still gets clue or clue-adjacent progress.
Failure adds cost, danger, time, or incomplete interpretation.
```

### 24.6 Off-Rails Expansion

Given:

```text
Mule driver is minor NPC with expansion seed.
```

When:

```text
Player follows mule driver instead of entering crypt.
```

Then:

```text
System detects expandable boundary.
Procedural planner proposes roadside/village scene.
Validator confirms connection to existing open loop.
Scene is committed.
Narrator presents transition.
```

### 24.7 Canonization

Given:

```text
Narrator previously mentioned a crow as atmosphere.
```

When:

```text
Player casts Speak with Animals and talks to the crow.
```

Then:

```text
System decides whether to canonize crow.
If canonized, crow becomes entity with limited knowledge.
Crow does not become secretly divine unless supported by seed/canon.
```

---

## 25. Final Summary

The MVP is interesting because it sits between two familiar pleasures:

```text
The self-guided autonomy of an old-school roguelike
+
The responsive, boundless feel of a tabletop RPG
```

The next evolution is to make the runtime less brittle.

That means:

- More Information / Ask DM becomes first-class
- Ask does not terminate the turn
- Ask can create soft contracts
- Adjudication must respect those contracts
- Intent classification must use constrained action/check vocabularies
- Critical clues cannot be lost behind failed rolls
- The DM model can expand the world procedurally, but only through proposal/validation
- The UI should remain dense, clear, and state-forward
- Images should support the imagination, not replace the table

The product identity is not “AI generates infinite fantasy.”

It is:

> A fair little adventure machine that lets an AI narrate while the engine keeps the table honest.
