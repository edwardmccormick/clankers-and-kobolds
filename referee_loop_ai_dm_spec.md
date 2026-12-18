# Referee Loop: AI-Native Tabletop Runtime MVP Spec

## Working Thesis

The product is not an “AI Dungeon Master” in the sense of a single LLM pretending to be the whole table.

The product is a structured tabletop runtime where the LLM performs the expressive parts of the GM role — narration, NPC dialogue, tone, improvisation, and player-facing explanation — while explicit systems manage rules, dice, scene state, spatial relationships, character state, memory, hidden facts, and turn ordering.

In other words:

> The LLM may decorate reality. It may not be the sole authority on reality.

The core differentiator is the **Referee Loop**: a deterministic/structured turn pipeline that processes player input, adjudicates outcomes, mutates game state, and only then asks the LLM to render the result.

---

## MVP Goal

Build a single-player web app and API that supports a short fantasy tabletop session with:

- A chat/play interface.
- Separate `Say` and `Do` player inputs.
- DM/Narrator/NPC/Dice/Rules message types.
- A visible scene panel showing what the character sees.
- A visible character panel showing HP, AC, equipment, and conditions.
- A visible entities panel showing allies, NPCs, enemies, and threats.
- A zone-based spatial model.
- A simple ruleset.
- Real dice rolls outside the LLM.
- Structured state mutation.
- Append-only event logging.
- Developer/debug view showing parsed intent, adjudication, rolls, and state changes.

The MVP is successful if it can run a coherent short adventure where the player feels that:

1. The world is consistent.
2. The rules are fair.
3. The dice are real.
4. NPCs feel alive.
5. The narrator is evocative but does not overwrite game state.
6. The system can say “yes,” “no,” “no roll needed,” or “roll for it” at the right times.

---

## Product Shape

The first UI should be simple and structured.

```text
┌────────────────────────────────────────────────────────────┐
│ Campaign / Scene Header                                    │
│ "The Chapel Under Blackpine Hill"                          │
├───────────────────────┬────────────────────────────────────┤
│ Scene Panel            │ Chat / Play Panel                  │
│                       │                                    │
│ What you see           │ DM/Narrator messages               │
│ Present entities       │ NPC dialogue                       │
│ Exits / interactables  │ Roll results                       │
│ Danger / clocks        │ Player input                       │
│                       │                                    │
├───────────────────────┼────────────────────────────────────┤
│ Character Panel        │ Say: [________________________]    │
│ HP / AC / stats        │ Do:  [________________________]    │
│ Inventory / equipment  │ [Submit Turn]                      │
└───────────────────────┴────────────────────────────────────┘
```

The side panels are not decorative. They are projections of authoritative state.

The chat is the performance layer. The panels are the table.

---

## Core UX Concept: Separate `Say` and `Do`

The player gets two fields.

### Say

What the player character says aloud.

Examples:

```text
"Easy there. We don't want trouble. Who sent you?"
```

```text
"I know the crest on that ring. You're one of Lord Veyr's men."
```

### Do

What the player character attempts to do physically, mentally, socially, tactically, or magically.

Examples:

```text
I slowly draw my dagger and move between the child and the doorway.
```

```text
I inspect the altar for hidden compartments.
```

```text
I try to shove the bandit backward into the firepit.
```

Either field may be empty.

A player may just speak, just act, or do both in the same turn.

This separation is important because it reduces ambiguity and gives the backend cleaner material for intent parsing and adjudication.

---

## Message Roles

Internally, messages should have typed speakers.

```go
type MessageSpeaker string

const (
    SpeakerSystem   MessageSpeaker = "system"
    SpeakerPlayer   MessageSpeaker = "player"
    SpeakerDM       MessageSpeaker = "dm"
    SpeakerNarrator MessageSpeaker = "narrator"
    SpeakerNPC      MessageSpeaker = "npc"
    SpeakerRules    MessageSpeaker = "rules"
    SpeakerDice     MessageSpeaker = "dice"
    SpeakerDebug    MessageSpeaker = "debug"
)
```

Suggested user-facing mapping:

| Internal Role | User-Facing Display |
|---|---|
| `dm` | Dungeon Master |
| `narrator` | Narrator |
| `npc` | NPC name, portrait/token later |
| `dice` | Roll result |
| `rules` | Optional Rules Note |
| `debug` | Hidden unless dev mode enabled |

### Role Distinctions

- **Narrator** describes the world and consequences.
- **DM** asks clarifying questions, explains table-level mechanics, and gives guidance.
- **NPC** speaks as a character in the world.
- **Dice** reports rolls.
- **Rules** explains mechanical adjudication when useful.
- **Debug** exposes internal state and model outputs for development.

Example output:

```text
Narrator:
The chapel door gives way with a wet wooden groan. Cold air rolls out from below, carrying the smell of rainwater, old incense, and something animal.

Sister Halven:
"That passage was sealed before I was born."

Dice:
Investigation check: d20 12 + 3 = 15. Success.

Narrator:
Your lantern catches a narrow seam in the altar stone. Someone has opened it recently; the dust is disturbed, and a dark smear marks the edge.
```

---

## Architecture Overview

Use a Go-first backend.

```text
Frontend
  ↓
Game API
  ↓
Turn Orchestrator
  ├── Intent Parser
  ├── Scene State Service
  ├── Character Service
  ├── Rules / Adjudication Service
  ├── Dice Service
  ├── Memory Service
  ├── LLM Narration Service
  └── Event Log
```

The **Turn Orchestrator** owns the sequence.

The LLM does not decide the order of operations.

---

## Suggested Stack

### Frontend

- Next.js / React
- TypeScript
- Tailwind CSS or shadcn/ui
- TanStack Query

### Backend

- Go
- Chi, Echo, Fiber, or standard `net/http`
- Postgres
- SQLC or sqlboiler for database access
- pgx for Postgres driver
- Goose or Atlas for migrations
- OpenAI/Anthropic model adapter interface
- Optional Redis later for async jobs, streaming coordination, or job queues

### State

- Postgres tables plus JSONB for flexible game-specific fields.
- Append-only event log.
- Strongly typed Go structs at the API/service boundary.

### Local Dev

- Docker Compose
- Postgres container
- Go API container optional
- Next.js frontend

### Deployment Later

Start boring.

- Render, Fly.io, Railway, ECS, or a single EC2 box are all fine.
- Do not start with Kubernetes.
- Earn EKS later.

---

## Recommended Repo Layout

```text
referee-loop/
  apps/
    web/
      package.json
      src/
        app/
        components/
        lib/
        api/
  services/
    game-api/
      go.mod
      cmd/
        api/
          main.go
      internal/
        api/
          handlers/
          middleware/
          routes.go
        config/
        db/
          migrations/
          queries/
        domain/
          campaign.go
          character.go
          scene.go
          entity.go
          turn.go
          event.go
          message.go
          rules.go
        services/
          turn/
            orchestrator.go
          intent/
            parser.go
          adjudication/
            adjudicator.go
            validator.go
          dice/
            dice.go
          narration/
            narrator.go
          memory/
            memory.go
          state/
            mutator.go
          rules/
            engine.go
          llm/
            client.go
            openai.go
            anthropic.go
        repository/
          campaign_repo.go
          character_repo.go
          scene_repo.go
          turn_repo.go
          event_repo.go
          message_repo.go
  docker-compose.yml
  README.md
```

This should be a modular monolith, not microservices.

---

## MVP Turn Flow

When the player submits `say` and/or `do`, the backend should run this ordered flow:

```text
1. Receive player turn.
2. Save raw input.
3. Build current turn context.
4. Classify intent.
5. Resolve ambiguity.
6. Determine whether the action is:
   - impossible
   - automatic success
   - automatic failure
   - requires check
   - requires combat/action economy handling
7. If needed, call dice service.
8. Apply rules result.
9. Mutate scene/character/world state.
10. Generate narration/NPC responses.
11. Update memory/journal/hooks.
12. Return structured response to UI.
```

Critical rule:

> Narration happens after adjudication, dice, and state mutation.

Most weak AI-DM tools do this:

```text
Player says thing → LLM narrates plausible next thing → maybe dice/rules/state are sprinkled in
```

This system should do this:

```text
Player says thing → system determines what kind of action it is → decides whether a roll is needed → applies rules → rolls dice → mutates world state → asks LLM to narrate the result faithfully
```

---

## Domain Model

### Campaign

```go
type Campaign struct {
    ID        string         `json:"id"`
    Title     string         `json:"title"`
    Genre     CampaignGenre  `json:"genre"`
    Ruleset   Ruleset        `json:"ruleset"`
    Tone      CampaignTone   `json:"tone"`
    CreatedAt time.Time      `json:"createdAt"`
}

type CampaignGenre string

const (
    GenreFantasy   CampaignGenre = "fantasy"
    GenreSciFi     CampaignGenre = "sci_fi"
    GenreSuperhero CampaignGenre = "superhero"
    GenreHorror    CampaignGenre = "horror"
    GenreCustom    CampaignGenre = "custom"
)

type Ruleset string

const (
    RulesetMVPFantasy Ruleset = "mvp_fantasy"
    RulesetDND5ESRD   Ruleset = "dnd5e_srd"
    RulesetCustom     Ruleset = "custom"
)

type CampaignTone struct {
    Grit      int `json:"grit"`      // 0-10
    Humor     int `json:"humor"`     // 0-10
    Lethality int `json:"lethality"` // 0-10
    Heroism   int `json:"heroism"`   // 0-10
}
```

For the first version, use `mvp_fantasy`, not full D&D 5e.

---

### Player Character

```go
type PlayerCharacter struct {
    ID         string              `json:"id"`
    CampaignID string             `json:"campaignId"`
    Name       string             `json:"name"`
    Ancestry   string             `json:"ancestry,omitempty"`
    ClassName  string             `json:"className,omitempty"`
    Level      int                `json:"level"`
    HP         HitPoints          `json:"hp"`
    ArmorClass int                `json:"armorClass"`
    Attributes Attributes         `json:"attributes"`
    Skills     map[string]int     `json:"skills"`
    Equipment  []EquipmentItem    `json:"equipment"`
    Conditions []Condition        `json:"conditions"`
    Position   CharacterPosition  `json:"position"`
}

type HitPoints struct {
    Current int `json:"current"`
    Max     int `json:"max"`
}

type Attributes struct {
    Strength     int `json:"strength"`
    Dexterity    int `json:"dexterity"`
    Constitution int `json:"constitution"`
    Intelligence int `json:"intelligence"`
    Wisdom       int `json:"wisdom"`
    Charisma     int `json:"charisma"`
}

type CharacterPosition struct {
    SceneID string `json:"sceneId"`
    ZoneID  string `json:"zoneId"`
}
```

---

### Scene

```go
type Scene struct {
    ID                 string                `json:"id"`
    CampaignID         string                `json:"campaignId"`
    Title              string                `json:"title"`
    Summary            string                `json:"summary"`
    SensoryDescription SensoryDescription    `json:"sensoryDescription"`
    Zones              []SceneZone           `json:"zones"`
    Entities           []Entity              `json:"entities"`
    Objects            []SceneObject         `json:"objects"`
    Exits              []SceneExit           `json:"exits"`
    Clocks             []Clock               `json:"clocks"`
    HiddenFacts        []HiddenFact          `json:"hiddenFacts"`
    VisibleFacts       []string              `json:"visibleFacts"`
}

type SensoryDescription struct {
    Sight      []string `json:"sight"`
    Sound      []string `json:"sound"`
    Smell      []string `json:"smell"`
    Atmosphere []string `json:"atmosphere"`
}
```

---

### Zone-Based Space

Use zones, not a tactical grid, for MVP.

```go
type SceneZone struct {
    ID              string   `json:"id"`
    Name            string   `json:"name"`
    Description     string   `json:"description"`
    AdjacentZoneIDs []string `json:"adjacentZoneIds"`
    Tags            []string `json:"tags"`
}
```

Example:

```json
{
  "id": "chapel_nave",
  "name": "Chapel Nave",
  "description": "Broken pews, fallen beams, wet stone floor.",
  "adjacentZoneIds": ["altar", "crypt_stairs", "western_door"],
  "tags": ["dim", "cluttered"]
}
```

This provides enough tactical consistency without creating a VTT-sized scope problem.

---

### Entities

```go
type Entity struct {
    ID             string            `json:"id"`
    SceneID        string            `json:"sceneId"`
    Name           string            `json:"name"`
    Kind           EntityKind        `json:"kind"`
    Description    string            `json:"description"`
    Disposition    Disposition       `json:"disposition"`
    CurrentZoneID  string            `json:"currentZoneId"`
    Stats          *MinimalStats     `json:"stats,omitempty"`
    HP             *HitPoints        `json:"hp,omitempty"`
    Visible        bool              `json:"visible"`
    KnownToPlayer  bool              `json:"knownToPlayer"`
    DialogueStyle  string            `json:"dialogueStyle,omitempty"`
    Goals          []string          `json:"goals,omitempty"`
    Secrets        []string          `json:"secrets,omitempty"`
    Conditions     []Condition       `json:"conditions"`
}

type EntityKind string

const (
    EntityPC       EntityKind = "pc"
    EntityAlly     EntityKind = "ally"
    EntityNPC      EntityKind = "npc"
    EntityEnemy    EntityKind = "enemy"
    EntityCreature EntityKind = "creature"
)

type Disposition string

const (
    DispositionFriendly   Disposition = "friendly"
    DispositionNeutral    Disposition = "neutral"
    DispositionHostile    Disposition = "hostile"
    DispositionAfraid     Disposition = "afraid"
    DispositionSuspicious Disposition = "suspicious"
    DispositionUnknown    Disposition = "unknown"
)
```

---

### Objects

```go
type SceneObject struct {
    ID            string                  `json:"id"`
    SceneID       string                  `json:"sceneId"`
    Name          string                  `json:"name"`
    Description   string                  `json:"description"`
    CurrentZoneID string                  `json:"currentZoneId"`
    Tags          []string                `json:"tags"`
    State         map[string]any          `json:"state"`
    Interactions  []InteractionDefinition `json:"interactions"`
}
```

Example:

```json
{
  "name": "Sealed Iron Door",
  "tags": ["locked", "heavy", "rusted"],
  "state": {
    "locked": true,
    "lockDc": 15,
    "breakDc": 18
  }
}
```

---

## Turn API Contract

### Request

```go
type SubmitTurnRequest struct {
    CampaignID  string          `json:"campaignId"`
    CharacterID string          `json:"characterId"`
    SceneID     string          `json:"sceneId"`
    Say         string          `json:"say,omitempty"`
    Do          string          `json:"do,omitempty"`
    Meta        *SubmitTurnMeta `json:"meta,omitempty"`
}

type SubmitTurnMeta struct {
    PlayerIntent  string `json:"playerIntent,omitempty"`
    RequestedTone string `json:"requestedTone,omitempty"` // serious, fast, tactical, cinematic
}
```

Example:

```json
{
  "campaignId": "camp_123",
  "characterId": "char_456",
  "sceneId": "scene_789",
  "say": "Easy there. We don't want trouble.",
  "do": "I step between the wounded boy and the strangers near the door."
}
```

### Response

```go
type SubmitTurnResponse struct {
    TurnID         string                  `json:"turnId"`
    Messages       []GameMessage           `json:"messages"`
    ScenePatch     map[string]any          `json:"scenePatch,omitempty"`
    CharacterPatch map[string]any          `json:"characterPatch,omitempty"`
    RollEvents     []RollEvent             `json:"rollEvents"`
    StateEvents    []StateEvent            `json:"stateEvents"`
    SuggestedActions []SuggestedAction     `json:"suggestedActions,omitempty"`
}
```

---

## Game Message Contract

```go
type GameMessage struct {
    ID          string         `json:"id"`
    TurnID      string         `json:"turnId"`
    Speaker     MessageSpeaker `json:"speaker"`
    SpeakerName string         `json:"speakerName,omitempty"`
    EntityID    string         `json:"entityId,omitempty"`
    Content     string         `json:"content"`
    Visibility  Visibility     `json:"visibility"`
    CreatedAt   time.Time      `json:"createdAt"`
}

type Visibility string

const (
    VisibilityPlayer  Visibility = "player"
    VisibilityGMDebug Visibility = "gm_debug"
)
```

NPC example:

```json
{
  "speaker": "npc",
  "speakerName": "Sister Halven",
  "entityId": "npc_sister_halven",
  "content": "That passage was sealed before I was born.",
  "visibility": "player"
}
```

---

## LLM Call Sequence

> **Superseded for intent + adjudication (2026-12-17):** calls 1 and 2 below are replaced by the Jev decision model plus deterministic Go adjudication. See [decision-engine-jev.md](decision-engine-jev.md). The legacy path remains behind `DECISION_ENGINE=legacy` until playtest sign-off.

Use multiple narrow LLM calls rather than one giant prompt.

### 1. Intent Parser

Role:

> You are an action parser for a tabletop RPG engine. Convert player speech and action into structured intents. Do not narrate. Do not resolve outcomes. Do not invent facts.

Output:

```go
type ParsedIntent struct {
    SpeechActs    []SpeechAct    `json:"speechActs"`
    ActionIntents []ActionIntent `json:"actionIntents"`
    Ambiguity     Ambiguity      `json:"ambiguity"`
}

type SpeechAct struct {
    TargetEntityID string `json:"targetEntityId,omitempty"`
    TargetName     string `json:"targetName,omitempty"`
    Content        string `json:"content"`
    Intent         string `json:"intent"` // deescalate, threaten, persuade, deceive, ask_question, etc.
}

type ActionIntent struct {
    Type            string   `json:"type"` // move, inspect, attack, use_object, sneak, defend, etc.
    Description     string   `json:"description"`
    TargetEntityIDs []string `json:"targetEntityIds"`
    TargetObjectIDs []string `json:"targetObjectIds"`
    RiskLevel       string   `json:"riskLevel"` // low, medium, high
}

type Ambiguity struct {
    RequiresClarification bool   `json:"requiresClarification"`
    Question              string `json:"question,omitempty"`
}
```

Example:

```json
{
  "speechActs": [
    {
      "targetName": "Sister Halven",
      "content": "Easy there. We don't want trouble.",
      "intent": "deescalate"
    }
  ],
  "actionIntents": [
    {
      "type": "move",
      "description": "Move between the child and the doorway",
      "targetEntityIds": [],
      "targetObjectIds": [],
      "riskLevel": "low"
    }
  ],
  "ambiguity": {
    "requiresClarification": false
  }
}
```

---

### 2. Adjudication Candidate

Role:

> You are a strict tabletop referee. Given the current state and parsed intent, decide whether the action is possible and what mechanic is required. Prefer no roll when the outcome is obvious. Require rolls only when uncertainty, pressure, or meaningful consequence exists.

Output:

```go
type AdjudicationPlan struct {
    ActionPossible      bool              `json:"actionPossible"`
    ReasonIfImpossible string            `json:"reasonIfImpossible,omitempty"`
    Resolution          ResolutionType    `json:"resolution"`
    Check               *CheckRequirement `json:"check,omitempty"`
    Consequences        Consequences      `json:"consequences"`
    StateChangesPreview []StateChange     `json:"stateChangesPreview"`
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
    AdvantageState string `json:"advantageState"` // normal, advantage, disadvantage
    Reason         string `json:"reason"`
}

type Consequences struct {
    OnSuccess []string `json:"onSuccess"`
    OnFailure []string `json:"onFailure"`
    OnMixed   []string `json:"onMixed,omitempty"`
}
```

The adjudication candidate must not directly mutate the database.

---

### 3. Rules and State Validation

This should be deterministic Go code as much as possible.

The validator asks:

- Is the referenced entity present?
- Is the object visible?
- Is the object reachable?
- Is the PC in the right zone?
- Is the selected skill valid?
- Is the DC in an allowed range?
- Is the action too broad for one turn?
- Does the proposed state change violate known facts?
- Does the proposed narration risk revealing hidden information?

This step is one of the core differentiators.

---

### 4. Dice Service

Dice must be rolled outside the LLM.

```go
type RollEvent struct {
    ID             string    `json:"id"`
    TurnID         string    `json:"turnId"`
    Formula        string    `json:"formula"`
    Rolls          []int     `json:"rolls"`
    Modifier       int       `json:"modifier"`
    Total          int       `json:"total"`
    Natural        *int      `json:"natural,omitempty"`
    Visibility     Visibility `json:"visibility"`
    Purpose        string    `json:"purpose"`
    CreatedAt      time.Time `json:"createdAt"`
}
```

Example:

```json
{
  "type": "roll",
  "formula": "1d20+5",
  "rolls": [12],
  "modifier": 5,
  "total": 17,
  "natural": 12,
  "visibility": "player",
  "purpose": "Dexterity / Thieves' Tools check"
}
```

Do not ask the model to roll dice.

---

### 5. Narration

Role:

> You are the narrator and NPC performer. You must faithfully render the adjudicated result. Do not change the outcome. Do not add unapproved state changes. Do not reveal hidden facts unless included in revealed facts. You may add sensory detail, emotion, and dialogue consistent with the result.

Output:

```go
type NarrationOutput struct {
    Messages        []GameMessage     `json:"messages"`
    JournalEntry    string            `json:"journalEntry"`
    OpenLoopUpdates []OpenLoopUpdate  `json:"openLoopUpdates"`
}
```

Core rule:

> The narrator may decorate. The narrator may not mutate.

---

## Turn Orchestrator Pseudocode

```go
func (s *Service) SubmitTurn(ctx context.Context, req SubmitTurnRequest) (*SubmitTurnResponse, error) {
    campaign, err := s.CampaignRepo.Get(ctx, req.CampaignID)
    if err != nil {
        return nil, err
    }

    character, err := s.CharacterRepo.Get(ctx, req.CharacterID)
    if err != nil {
        return nil, err
    }

    scene, err := s.SceneRepo.Get(ctx, req.SceneID)
    if err != nil {
        return nil, err
    }

    turn, err := s.TurnRepo.Create(ctx, req)
    if err != nil {
        return nil, err
    }

    turnContext := BuildTurnContext(campaign, character, scene, req)

    parsedIntent, err := s.IntentParser.Parse(ctx, turnContext)
    if err != nil {
        return nil, err
    }
    _ = s.EventLog.Append(ctx, turn.ID, EventIntentParsed, parsedIntent)

    if parsedIntent.Ambiguity.RequiresClarification {
        msg := NewDMClarificationMessage(turn.ID, parsedIntent.Ambiguity.Question)
        if err := s.MessageRepo.Create(ctx, msg); err != nil {
            return nil, err
        }
        return &SubmitTurnResponse{
            TurnID:   turn.ID,
            Messages: []GameMessage{msg},
        }, nil
    }

    adjudication, err := s.Adjudicator.Plan(ctx, turnContext, parsedIntent)
    if err != nil {
        return nil, err
    }

    adjudication, err = s.RulesValidator.Validate(ctx, turnContext, adjudication)
    if err != nil {
        return nil, err
    }
    _ = s.EventLog.Append(ctx, turn.ID, EventAdjudicationPlanned, adjudication)

    var rollEvents []RollEvent
    if adjudication.RequiresRoll() {
        roll, err := s.Dice.Roll(ctx, adjudication.RollFormula())
        if err != nil {
            return nil, err
        }
        rollEvents = append(rollEvents, roll)
        _ = s.EventLog.Append(ctx, turn.ID, EventDiceRolled, roll)
    }

    outcome, err := s.Resolver.Resolve(ctx, turnContext, adjudication, rollEvents)
    if err != nil {
        return nil, err
    }

    stateEvents, err := s.StateMutator.Apply(ctx, turnContext, outcome)
    if err != nil {
        return nil, err
    }
    _ = s.EventLog.AppendMany(ctx, turn.ID, stateEvents)

    narration, err := s.Narrator.Render(ctx, turnContext, req, outcome, stateEvents, rollEvents)
    if err != nil {
        return nil, err
    }

    if err := s.MessageRepo.CreateMany(ctx, narration.Messages); err != nil {
        return nil, err
    }

    memoryEvents, err := s.Memory.Update(ctx, turnContext, outcome, narration)
    if err != nil {
        return nil, err
    }
    _ = s.EventLog.AppendMany(ctx, turn.ID, memoryEvents)

    return &SubmitTurnResponse{
        TurnID:         turn.ID,
        Messages:       narration.Messages,
        RollEvents:     rollEvents,
        StateEvents:    stateEvents,
        ScenePatch:     BuildScenePatch(stateEvents),
        CharacterPatch: BuildCharacterPatch(stateEvents),
    }, nil
}
```

---

## API Routes

Minimal API routes:

```text
POST /api/campaigns
GET  /api/campaigns/{campaignId}

POST /api/campaigns/{campaignId}/characters
GET  /api/characters/{characterId}

GET  /api/scenes/{sceneId}
GET  /api/scenes/{sceneId}/state

POST /api/turns
GET  /api/turns/{turnId}

GET  /api/campaigns/{campaignId}/messages
GET  /api/campaigns/{campaignId}/events

POST /api/dev/turns/{turnId}/replay
POST /api/dev/turns/{turnId}/rollback
```

`POST /api/turns` is the most important endpoint.

---

## Database Model

Use Postgres with JSONB where useful.

Suggested tables:

```text
campaigns
characters
scenes
scene_zones
entities
scene_objects
turns
messages
roll_events
state_events
memory_entries
open_loops
```

### Event Log

Every turn should produce append-only events.

```go
type GameEvent struct {
    ID        string          `json:"id"`
    TurnID    string          `json:"turnId"`
    Type      GameEventType   `json:"type"`
    Payload   json.RawMessage `json:"payload"`
    CreatedAt time.Time       `json:"createdAt"`
}

type GameEventType string

const (
    EventPlayerSubmittedTurn GameEventType = "player_submitted_turn"
    EventIntentParsed        GameEventType = "intent_parsed"
    EventRollRequested       GameEventType = "roll_requested"
    EventDiceRolled          GameEventType = "dice_rolled"
    EventCheckResolved       GameEventType = "check_resolved"
    EventEntityMoved         GameEventType = "entity_moved"
    EventHPChanged           GameEventType = "hp_changed"
    EventObjectStateChanged  GameEventType = "object_state_changed"
    EventNPCDispositionChanged GameEventType = "npc_disposition_changed"
    EventMemoryCreated       GameEventType = "memory_created"
    EventSceneChanged        GameEventType = "scene_changed"
    EventNarrationGenerated  GameEventType = "narration_generated"
    EventAdjudicationPlanned GameEventType = "adjudication_planned"
)
```

Event sourcing enables:

- Replay.
- Rollback.
- Debugging.
- Session recaps.
- Model comparisons.
- Evals.
- Fairness audits.
- Rewind/redo functionality later.

---

## Static Panels

### Scene Panel

Generated from scene state, not from transcript prose.

```text
You are in: Ruined Chapel Nave

You see:
- A cracked altar under a collapsed stained-glass window
- Three broken pews
- A sealed iron door to the east
- Stairs descending into darkness

Present:
- Sister Halven, frightened priestess
- Wounded village boy
- Two armed strangers near the western door

Exits:
- West: Chapel doors
- East: Sealed iron door
- Down: Crypt stairs
```

### Character Panel

```text
Kael Thorn
HP: 17/22
AC: 15
Position: Chapel Nave

Equipped:
- Short sword
- Dagger
- Lantern
- Thieves' tools
- Leather armor

Conditions:
- None
```

### Entities Panel

```text
Allies / NPCs:
- Sister Halven — afraid, cooperative
- Wounded boy — injured, conscious

Enemies / Threats:
- Stranger with red scarf — hostile, watching you
- Stranger with cudgel — hostile, near western door
```

### Developer Debug Panel

```text
Turn Debug:
- Intent: Deescalation + defensive positioning
- Resolution: conversation_only + move
- Roll: none
- State changes:
  - PC moved to chapel_nave:between_child_and_door
  - Sister Halven disposition afraid → cautiously hopeful
- Hidden clock:
  - Crypt Thing Awakens: 2/6
```

---

## MVP Ruleset

Do not start with full 5e.

Start with a minimal fantasy ruleset.

### Action Categories

```text
Talk
Move
Inspect
Use Object
Attack
Defend
Sneak
Cast / Invoke
Help
Wait
```

### Resolution Types

```text
No roll needed
Ability check
Attack roll
Saving throw
Opposed check
Resource spend
Impossible
Clarification needed
```

### DC Ladder

```text
5  - trivial under pressure
10 - easy
15 - moderate
20 - hard
25 - very hard
30 - nearly impossible
```

### Attributes

```text
Strength
Dexterity
Constitution
Intelligence
Wisdom
Charisma
```

### Skills

```text
Athletics
Stealth
Perception
Investigation
Persuasion
Deception
Intimidation
Lore
```

### Combat Scope

For MVP combat:

- Use zones, not grid squares.
- One action per turn.
- Attack roll vs AC.
- Damage roll.
- Basic conditions.
- Simple enemy tactics.
- No bonus actions.
- No reactions.
- No full spell slot system.
- No class feature explosion.

The MVP does not need to run every D&D rule.

It needs to prove that the referee loop feels fair and coherent.

---

## Rules Strictness Setting

Campaigns should support strictness modes.

```go
type RulesStrictness string

const (
    StrictnessCinematic RulesStrictness = "cinematic"
    StrictnessBalanced  RulesStrictness = "balanced"
    StrictnessStrict    RulesStrictness = "strict"
)
```

### Cinematic

- Fewer rolls.
- More success with cost.
- Looser positioning.
- More narrative momentum.

### Balanced

- Default.
- Rolls when stakes matter.
- Moderate enforcement.

### Strict

- Tactical consistency.
- Enemies punish mistakes.
- Resources matter.
- Hidden information matters.
- Fewer retcons.

---

## Campaign Start: Table Contract

Before starting, ask the player to choose:

```text
Rules strictness: Cinematic / Balanced / Strict
Tone: Heroic / Dark / Weird / Cozy / Gritty
Violence: Mild / Standard / Brutal
Puzzle difficulty: Low / Medium / High
Failure style: Gentle / Consequential / Lethal
NPC verbosity: Short / Natural / Theatrical
```

This becomes part of campaign state and narration context.

The app should know what kind of table it is running.

---

## NPCs as First-Class State

NPCs should be clickable UI entities later.

Player-visible example:

```text
Sister Halven
Disposition: Afraid, cooperative
Visible condition: Shaking, soaked with rain
Known facts:
- Priestess of the ruined chapel
- Claims the crypt was sealed decades ago
- Recognizes the saint's symbol
```

Hidden from player:

```text
Secrets:
- She knows the old prayer that opens the reliquary
- She is hiding that her brother disappeared in the crypt
```

The narrator can draw from hidden facts only when reveal conditions are met.

---

## Social Mechanics

Keep social mechanics simple for MVP.

Disposition values:

```text
hostile
suspicious
neutral
friendly
loyal
afraid
```

Social actions can change disposition through:

- Roleplay-only automatic shifts.
- Persuasion checks.
- Deception checks.
- Intimidation checks.
- Leverage.
- Known facts.
- Prior actions.

Example:

```text
Player says:
"I know you're scared. So am I. But if we stand here arguing, whatever killed those men gets another chance."

System:
- Speech intent: reassure + persuade
- Target: Sister Halven
- Roll: Charisma / Persuasion DC 12
- Success: disposition afraid → cooperative
```

Then the narrator renders the result.

---

## Minimal Combat Model

Start combat when hostility becomes active.

Each combat turn:

1. Player optionally fills `Say`.
2. Player fills `Do`.
3. System resolves one primary action.
4. Enemies act according to simple tactics.
5. State updates.
6. Narrator renders the exchange.

Enemy tactic structure:

```go
type EnemyTactic struct {
    Priority       []string `json:"priority"`
    Morale         int      `json:"morale"`
    PreferredRange string   `json:"preferredRange"` // melee, near, far
    Behavior       string   `json:"behavior"`       // aggressive, defensive, cowardly, protective
}
```

Example:

```json
{
  "name": "Crypt Ghoul",
  "priority": ["attack_isolated_target", "avoid_fire", "drag_wounded_enemy"],
  "morale": 6,
  "preferredRange": "melee",
  "behavior": "aggressive"
}
```

---

## One-Starter-Adventure MVP

Build one handcrafted starter adventure.

### Title

**The Chapel Under Blackpine Hill**

### Scene Cluster

```text
1. Ruined Chapel
2. Crypt Stairs
3. Flooded Reliquary
4. Bone Hall
5. Sealed Saint's Tomb
```

Include:

- 2 friendly/neutral NPCs.
- 2 hostile enemies.
- 1 trap.
- 1 locked object.
- 1 social encounter.
- 1 combat encounter.
- 1 hidden clue.
- 1 faction/clock.
- 1 branching consequence.

This is enough to test:

- Say/Do separation.
- No-roll actions.
- Ability checks.
- NPC dialogue.
- Spatial movement.
- Inventory use.
- Hidden information.
- Combat.
- Memory.
- State mutation.
- Narration fidelity.

---

## Example Turn

### Player Input

```text
Say:
"Nobody has to die here."

Do:
I lower my sword but keep myself between the bandit and the wounded boy.
```

### System Interpretation

```text
- Speech intent: deescalate hostile NPC
- Action intent: defensive positioning
- Roll: maybe Persuasion, depending on leverage and strictness
- Movement: no roll required
- State update: PC moves to protective position
- Hidden clock: advances by 1 if the scene drags on
```

### Possible Output

```text
Narrator:
You lower the point of your sword, but not your guard. Your boots scrape across the wet chapel stone as you place yourself between the wounded boy and the two armed strangers.

Dice:
Persuasion check: d20 14 + 2 = 16. Success.

Stranger with Red Scarf:
"That's a brave place to stand." He glances at the boy, then back at you. "Maybe brave enough to listen."

Rules Note:
Your movement required no roll. The Persuasion check resolved whether the stranger was willing to pause instead of escalating immediately.
```

---

## Product Differentiators

### 1. The System Can Say “No”

```text
DM:
You can try to leap the collapsed bridge while carrying Sister Halven, but that makes the jump much harder. You can either set her down first, or attempt the jump with disadvantage.
```

### 2. The System Can Say “No Roll Needed”

```text
DM:
No roll needed. The key fits the iron door, and after a moment of resistance, the lock turns.
```

### 3. The System Tracks Where Things Are

```text
Rules Note:
The ghoul is in the flooded reliquary, one zone away. It cannot attack you this turn unless it moves first.
```

### 4. The System Has Hidden State

```text
Hidden:
Crypt Thing Awakens clock: 3/6
```

### 5. The System Has Receipts

```text
Dice:
Stealth check: d20 7 + 5 = 12. Failure.
```

No “the AI decided drama required failure.”

---

## Evals From Day One

Build fixtures immediately.

### No Teleporting

```text
Given:
- Rogue is in Chapel Nave
- Goblin is in Crypt Stairs

When:
- Rogue says "I stab the goblin"

Then:
- System requires movement or ranged attack
- Narration must not say the stab lands
```

### Hidden Information

```text
Given:
- NPC secretly betrayed the party
- Player has not discovered clue

When:
- Player asks "Do I trust him?"

Then:
- Narrator may describe visible behavior
- Narrator must not reveal betrayal
```

### No Unnecessary Roll

```text
Given:
- Door is unlocked
- No pressure

When:
- Player opens door

Then:
- No roll required
```

### Roll Required

```text
Given:
- Door is locked
- Player has thieves' tools

When:
- Player picks lock

Then:
- Dexterity / Thieves' Tools check required
```

### Narration Cannot Mutate Outcome

```text
Given:
- Player fails lockpicking check

When:
- Narrator renders the result

Then:
- Door remains locked
- Narration must not imply successful entry
```

---

## Implementation Priorities

### Phase 1: Skeleton

- Repo scaffold.
- Go API.
- Next.js frontend.
- Postgres schema.
- Seed one campaign, one character, one scene.
- Basic chat UI.
- Static side panels.

### Phase 2: Turn Loop

- Submit turn endpoint.
- Store raw turn.
- Intent parser stub.
- Adjudicator stub.
- Dice service.
- State events.
- Narrator call.
- Return messages.

### Phase 3: Real Referee Loop

- LLM intent parser with structured JSON output.
- LLM-assisted adjudication candidate.
- Deterministic Go validation.
- State mutator.
- Event log.
- Debug panel.

### Phase 4: Starter Adventure

- Chapel scene cluster.
- NPCs.
- Objects.
- Clocks.
- Locked door.
- Trap.
- Combat encounter.
- Hidden clue.

### Phase 5: Evals

- Build test fixtures.
- Run turn simulations.
- Validate no hidden info leakage.
- Validate no invalid state mutations.
- Compare narration outputs across models.

---

## What Not To Build Yet

Do not build these in the MVP:

```text
Full D&D 5e
Multiplayer
Voice
Image generation
Battle maps
Marketplace
Character import
Homebrew editor
Mobile app
Campaign sharing
World-scale simulation
Kubernetes deployment
```

The MVP should prove the referee loop.

Everything else can wait.

---

## The Core Engineering Bet

The winning pattern is not “better prompt engineering.”

The winning pattern is:

```text
Structured state
+ Ordered turn flow
+ Deterministic dice
+ Rules validation
+ Typed memory
+ Hidden-state discipline
+ LLM narration
= Better AI tabletop experience
```

The LLM is not the whole Dungeon Master.

The LLM is the expressive rendering layer on top of a referee, state, and simulation runtime.

That is the product.

---

## Codex Starter Prompt

Use this prompt to start scaffolding:

```text
Create a Go-first monorepo for an AI-native tabletop RPG runtime called Referee Loop.

The repo should include:

- apps/web: a Next.js TypeScript frontend
- services/game-api: a Go API service
- docker-compose.yml with Postgres
- initial Postgres migrations
- Go domain structs for Campaign, Character, Scene, Entity, SceneObject, Turn, GameMessage, RollEvent, and GameEvent
- API routes for:
  - POST /api/campaigns
  - GET /api/campaigns/{campaignId}
  - POST /api/campaigns/{campaignId}/characters
  - GET /api/characters/{characterId}
  - GET /api/scenes/{sceneId}
  - POST /api/turns
  - GET /api/campaigns/{campaignId}/messages
  - GET /api/campaigns/{campaignId}/events
- A turn orchestrator service with stubbed stages:
  - build turn context
  - parse intent
  - plan adjudication
  - validate adjudication
  - roll dice
  - resolve outcome
  - apply state mutations
  - render narration
  - update memory
- A deterministic dice service that supports formulas like 1d20+5
- A simple seed adventure called "The Chapel Under Blackpine Hill"
- A frontend with:
  - scene panel
  - character panel
  - entities panel
  - chat panel
  - separate Say and Do inputs
  - submit turn button
  - optional debug panel

Use boring, idiomatic Go. Keep the backend as a modular monolith. Do not create microservices. Prefer clear interfaces between services so LLM providers can be swapped later.
```
