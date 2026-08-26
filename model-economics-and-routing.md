# Clankers and Kobolds — Model Economics, Inference Routing, and Early Monetization Plan

## Purpose

This document captures the “before productizing” cost strategy for **Clankers and Kobolds**.

The product is an AI-native tabletop RPG engine. That makes token economics part of the product architecture, not an afterthought. The core risk is obvious:

> We build a delightful experience, people use it heavily, and every enthusiastic free user becomes a small recurring loss.

Or, less politely:

> “We’re losing $5 per customer, but we’ll make it up in volume.”

That cannot be the plan.

This document defines a practical approach for reducing early burn while preserving product quality:

- classify interactions by cost;
- route each task to the cheapest model that can do it well;
- aggressively use local/Ollama models where appropriate;
- keep frontier models for genuinely hard jobs;
- separate free play, builder mode, image generation, and procedural expansion;
- monetize early enough that usage validates willingness to pay, not just willingness to consume free AI.

---

## 1. Core Economic Principle

Do not think in terms of “one player turn = one AI call.”

A turn is actually a pipeline:

```text
Player input
→ intent detection
→ state lookup
→ rules/adjudication
→ dice
→ state mutation
→ narration
→ memory update
→ optional procedural expansion
→ optional recap/prep cards
```

Each step has different cost and intelligence requirements.

The product should appear to the user as one coherent AI DM, but internally it should be a thrifty little goblin accounting department.

> Spend intelligence where it creates player value.  
> Use code, cache, templates, and small models everywhere else.

---

## 2. Do Not Price All Interactions the Same

The app should distinguish interaction classes.

| Interaction | Example | Cost Profile | Suggested Free Policy |
|---|---|---:|---|
| Ask DM / More Info | “How far away is the ghoul?” | Very low | High allowance |
| Simple state action | “I pick up the lantern.” | Low | Counts lightly or normally |
| Adjudicated action | “I pick the lock quietly.” | Medium | Counts as adventure action |
| Complex action | “I deceive the guards while signaling my ally to flank.” | Medium-high | Counts as adventure action, possibly heavier internally |
| Procedural expansion | “I leave the dungeon and follow the mule driver.” | High | Limited |
| Adventure generation | “Create a full scenario.” | Very high | Tightly limited or paid |
| Image generation | “Show me this NPC.” | Very high | Separate quota or paid only |
| Recap/export | “Summarize the last session.” | Low-medium | Limited but cheap |

A simple daily turn limit is useful, but blunt. The better model is:

> Let players talk to the table freely. Charge the budget when the machine has to think, expand, or create.

---

## 3. Recommended Free-Tier Shape

A strong initial free tier might look like this:

```text
Free
- Starter adventures
- 20–30 adventure actions/day
- generous Ask DM / More Info allowance
- 1 custom character/day
- 1 small adventure seed/week
- limited procedural expansion
- no automatic image generation
- no full campaign generation
```

The exact numbers should be tuned after instrumentation, but the shape matters.

### Why Ask DM Should Be Generous

Ask DM / More Info is not just a feature. It is a cost-control mechanism.

A player who can ask:

```text
Would this consume my action?
Can I reach the altar?
What can I tell about the ring at a glance?
Would this be dangerous?
```

is less likely to submit vague, contradictory, expensive turns that require retries, repairs, or long explanations.

Clarification is cheap. Repairing bad adjudication is expensive.

---

## 4. Interaction Cost Classes

Add a cost class to the runtime before doing expensive work.

```go
type CostClass string

const (
    CostFreeish       CostClass = "freeish"        // Ask DM, state lookup, rules clarification
    CostCheap         CostClass = "cheap"          // simple narration or extraction
    CostNormal        CostClass = "normal"         // normal adjudicated turn
    CostExpensive     CostClass = "expensive"      // procedural expansion
    CostVeryExpensive CostClass = "very_expensive" // adventure/image generation
)
```

A first-pass classifier should run before the full turn loop.

```go
type CostEstimate struct {
    CostClass     CostClass `json:"costClass"`
    Reason        string    `json:"reason"`
    ExpectedCalls int       `json:"expectedCalls"`
    MaxBudgetUSD  float64   `json:"maxBudgetUsd"`
}
```

---

## 5. Turn Complexity Routing

Classify turn complexity early.

```go
type TurnComplexity string

const (
    TurnTrivial     TurnComplexity = "trivial"
    TurnSimple      TurnComplexity = "simple"
    TurnAdjudicated TurnComplexity = "adjudicated"
    TurnComplex     TurnComplexity = "complex"
    TurnExpansion   TurnComplexity = "expansion"
)
```

| Complexity | Example | Handling |
|---|---|---|
| Trivial | “I pick up the lantern.” | Mostly deterministic, cheap narration |
| Simple | “I ask Sister Halven her name.” | Cheap NPC/dialogue path |
| Adjudicated | “I pick the lock quietly.” | Rules + dice + normal narration |
| Complex | “I lie to the guards while signaling my ally.” | Stronger adjudication/narration |
| Expansion | “I abandon the crypt and follow the mule driver.” | Procedural proposal + validation |

---

## 6. Model Routing Strategy

The product should support multiple providers and local models from the beginning.

The routing goal:

> Use the cheapest model that clears the reliability bar for each use case.

### 6.1 Use-Case Routing Table

| Use Case | Default Model Tier | Escalate When |
|---|---|---|
| Intent classification | Local/Ollama or cheapest hosted | Low confidence, multi-action ambiguity |
| Ask DM: scene clarification | Deterministic + cheap model | Hidden-info risk |
| Ask DM: mechanics preview | Go rules + cheap model | Contract implications are complex |
| Contract matching | Deterministic + local/cheap model | Low confidence |
| Rules validation | Go code | Never, unless unsupported ruleset |
| Dice rolling | Go code | Never |
| Simple narration | Cheap hosted or local if acceptable | Tone/pivotal scene |
| NPC dialogue | Cheap/mid model | Major NPC or high-stakes social scene |
| Procedural expansion | Strong model | Usually expensive by definition |
| Adventure generation | Strong model, async | Paid/quota only |
| Recaps | Cheap/local model | Long campaign conflict |
| Consistency critic | Cheap/local model | High-risk state mutation |

### 6.2 Practical Provider Mix

Early candidates:

| Provider / Runtime | Best Use |
|---|---|
| Google Gemini free/cheap tier | Alpha subsidy, narration, Ask DM, drafts |
| AWS Bedrock Nova Micro/Lite | Cheap production baseline, structured tasks |
| Anthropic Haiku | Reliable lightweight hosted model |
| GroqCloud | Very fast low-latency inference for supported models |
| OpenRouter | Model bakeoffs, fallback experimentation |
| Ollama local models | Intent, classification, summaries, contract matching, offline/dev |
| Frontier models | Procedural expansion, high-stakes narration, complex adventure building |

Do not depend on any provider’s free tier as a business model. Treat free tiers as R&D subsidy and beta subsidy.

---

## 7. Go Model Router Interface

Make model routing a first-class service.

```go
type ModelCapability string

const (
    CapabilityJSON        ModelCapability = "json"
    CapabilityToolUse     ModelCapability = "tool_use"
    CapabilityLongContext ModelCapability = "long_context"
    CapabilityCreative    ModelCapability = "creative"
    CapabilityCheap       ModelCapability = "cheap"
    CapabilityFast        ModelCapability = "fast"
    CapabilityLocal       ModelCapability = "local"
)

type ModelUseCase string

const (
    UseIntent        ModelUseCase = "intent"
    UseDMInquiry    ModelUseCase = "dm_inquiry"
    UseAdjudication ModelUseCase = "adjudication"
    UseNarration    ModelUseCase = "narration"
    UseNPCDialogue  ModelUseCase = "npc_dialogue"
    UseExpansion    ModelUseCase = "expansion"
    UseSummary      ModelUseCase = "summary"
    UseCritic       ModelUseCase = "critic"
    UseEmbedding    ModelUseCase = "embedding"
)

type ModelRequest struct {
    UseCase      ModelUseCase       `json:"useCase"`
    System       string             `json:"system"`
    Prompt       string             `json:"prompt"`
    SchemaName   string             `json:"schemaName,omitempty"`
    MaxTokens    int                `json:"maxTokens"`
    Temperature  float64            `json:"temperature"`
    RequiredCaps []ModelCapability  `json:"requiredCaps"`
    MaxCostUSD   float64            `json:"maxCostUsd"`
}

type ModelResponse struct {
    Text         string  `json:"text,omitempty"`
    JSON         []byte  `json:"json,omitempty"`
    Model        string  `json:"model"`
    Provider     string  `json:"provider"`
    InputTokens  int     `json:"inputTokens"`
    OutputTokens int     `json:"outputTokens"`
    CostUSD      float64 `json:"costUsd"`
    LatencyMS    int     `json:"latencyMs"`
}

type ModelRouter interface {
    Complete(ctx context.Context, req ModelRequest) (ModelResponse, error)
}
```

---

## 8. Config-Driven Model Assignment

Model assignment should be config, not architecture.

```yaml
models:
  intent:
    primary: ollama:qwen2.5:3b-instruct
    fallback: bedrock:nova-micro
    second_fallback: google:gemini-flash-lite
    max_cost_usd: 0.00005

  dm_inquiry:
    primary: bedrock:nova-lite
    fallback: google:gemini-flash-lite
    max_cost_usd: 0.0002

  narration:
    primary: google:gemini-flash
    fallback: anthropic:haiku
    max_cost_usd: 0.001

  npc_dialogue:
    primary: google:gemini-flash
    fallback: anthropic:haiku
    max_cost_usd: 0.001

  summary:
    primary: ollama:llama3.2:3b
    fallback: bedrock:nova-micro
    max_cost_usd: 0.0001

  critic:
    primary: ollama:qwen2.5:7b-instruct
    fallback: bedrock:nova-lite
    max_cost_usd: 0.0002

  expansion:
    primary: anthropic:sonnet
    fallback: google:gemini-pro
    max_cost_usd: 0.01
```

The exact models will change. The router should not care.

---

## 9. Ollama Integration

Ollama should be integrated early, even if hosted models are currently cheap/free.

Why?

- It gives a local/dev path.
- It allows cheap/offline testing.
- It can handle high-volume low-stakes tasks.
- It reduces dependency on provider free tiers.
- It creates a future path for BYO/self-host users.
- It allows repeatable evals against pinned local models.

### 9.1 Best Ollama Use Cases

| Task | Ollama Suitability |
|---|---|
| Intent classification | High |
| Basic action mapping | High |
| Skill/check candidate selection | Medium-high |
| Contract matching | Medium-high |
| Ask DM for obvious visible-state questions | Medium |
| Session summarization | Medium-high |
| Prep card generation | Medium |
| Consistency critic | Medium |
| Final narration | Variable |
| Procedural expansion | Usually lower, unless model is strong |
| Full adventure generation | Usually lower, unless quality bar is loose |

### 9.2 Ollama Provider Interface

```go
type OllamaProvider struct {
    BaseURL string
    Client  *http.Client
}

type OllamaGenerateRequest struct {
    Model   string                 `json:"model"`
    Prompt  string                 `json:"prompt"`
    System  string                 `json:"system,omitempty"`
    Stream  bool                   `json:"stream"`
    Format  any                    `json:"format,omitempty"`
    Options map[string]interface{} `json:"options,omitempty"`
}

type OllamaGenerateResponse struct {
    Model              string `json:"model"`
    Response           string `json:"response"`
    Done               bool   `json:"done"`
    PromptEvalCount    int    `json:"prompt_eval_count"`
    EvalCount          int    `json:"eval_count"`
    TotalDuration      int64  `json:"total_duration"`
    LoadDuration       int64  `json:"load_duration"`
    PromptEvalDuration int64  `json:"prompt_eval_duration"`
    EvalDuration       int64  `json:"eval_duration"`
}
```

### 9.3 Example Ollama Intent Prompt

System:

```text
You are an intent classifier for a tabletop RPG engine.
Return only valid JSON matching the requested schema.
Choose action and skill values only from the allowed enum lists.
Do not narrate.
Do not resolve the outcome.
Do not invent scene facts.
```

User prompt:

```text
Player Act:
I duck behind the broken pews and try to vanish before the ghoul sees me.

Current Scene:
- Player is in Chapel Nave.
- Broken pews provide partial cover.
- Ghoul is entering from Crypt Stairs.
- Light is dim.

Allowed Basic Actions:
talk, move, inspect, use_object, attack, defend, hide, sneak, cast, help, wait, search, travel, ask_dm

Allowed Skills:
acrobatics, athletics, deception, insight, investigation, perception, persuasion, stealth, survival, arcana, history, religion

Return IntentResult JSON.
```

### 9.4 Local Model Candidates to Evaluate

Initial Ollama models to test:

```text
qwen2.5:3b-instruct
qwen2.5:7b-instruct
llama3.2:3b
llama3.1:8b-instruct
mistral:7b-instruct
gemma2:2b
gemma2:9b
phi3.5
```

For intent detection, prefer:

- valid JSON rate;
- enum compliance;
- low latency;
- low memory;
- stable behavior;
- good confidence calibration.

### 9.5 Eval Before Trust

Create eval suites:

```text
intent_classification_eval.jsonl
contract_matching_eval.jsonl
ask_dm_clarification_eval.jsonl
summary_eval.jsonl
hidden_info_leak_eval.jsonl
```

Track:

- valid JSON rate;
- schema validity;
- enum validity;
- action accuracy;
- skill/check accuracy;
- hidden-info leakage;
- latency;
- tokens/sec;
- escalation rate.

A local model is useful if it can do a boring job reliably.

---

## 10. Escalation Strategy

Cheap models should be allowed to say “I’m not sure.”

Add confidence-based escalation.

```go
type RoutedResult[T any] struct {
    Result           T       `json:"result"`
    Provider         string  `json:"provider"`
    Model            string  `json:"model"`
    Confidence       float64 `json:"confidence"`
    Escalated        bool    `json:"escalated"`
    EscalationReason string  `json:"escalationReason,omitempty"`
}
```

Escalate when:

- model confidence is low;
- JSON/schema validation fails;
- enum values are invalid;
- the action is complex;
- the turn touches hidden information;
- the proposal would mutate major state;
- the user is in combat;
- a DM contract would be violated;
- the result would kill a character or close a major hook.

---

## 11. Deterministic Code Beats Tokens

Do not use a model for work that Go can do.

Always deterministic:

- dice rolling;
- roll formulas;
- HP changes;
- inventory updates;
- entity movement once adjudicated;
- checking scene adjacency;
- checking object existence;
- basic action availability;
- active contract retrieval;
- clock increments;
- event logging;
- quota accounting;
- cost accounting.

Mostly deterministic:

- DC ladders;
- advantage/disadvantage rules;
- combat action economy;
- skill enum validation;
- contract expiration;
- visibility/reachability checks.

The model should not be paid to remember that a d20 has 20 sides.

---

## 12. Cache and Precompute Aggressively

Cacheable artifacts:

- rules explanations;
- DC ladder text;
- generated scene summaries;
- “what is obvious at a glance?”;
- interactable object list;
- likely checks for a scene;
- NPC style cards;
- scenario embeddings;
- prep cards;
- affordances;
- prior DM contracts;
- starter adventure content;
- recaps.

When a scene loads, precompute:

```text
- obvious visible facts
- interactable objects
- possible exits
- available NPCs
- likely Ask DM answers
- likely checks
- tone/style hints
```

Then many Ask DM calls become retrieval + small synthesis, or even deterministic.

---

## 13. Reduce Prose Token Spend with State-Rendered UI

The UI already displays:

- current scene;
- objects;
- exits;
- entities;
- character state;
- equipment;
- conditions;
- clocks.

So the narrator does not need to restate everything.

Bad expensive narration:

```text
The ruined chapel stretches before you, with broken pews, a cracked altar, a sealed iron door to the east, stairs descending to the crypt, Sister Halven trembling beside the wounded boy, and two armed strangers near the western door...
```

Better cheaper narration:

```text
Rain taps through the broken roof. Sister Halven keeps one hand on the boy’s shoulder while the strangers watch you from the western door.
```

Let the UI carry state. Let the LLM carry atmosphere.

---

## 14. Verbosity as a Cost Lever

Add narration length settings:

```text
Terse
Balanced
Rich
```

Default free users to `Balanced` or `Terse`.

Paid users can access richer narration, but do not make the free tier feel broken. Rich narration should feel luxurious, not mandatory.

---

## 15. Summarization and Context Control

Never send the whole transcript forever.

Use:

```text
recent turn window
+ structured state
+ current scene
+ nearby entities
+ active contracts
+ relevant open loops
+ retrieved memory snippets
+ character state
```

Maintain structured summaries:

```go
type SessionSummary struct {
    RecentEvents     []string         `json:"recentEvents"`
    CanonicalChanges []string         `json:"canonicalChanges"`
    NPCUpdates       []NPCUpdate      `json:"npcUpdates"`
    OpenLoopUpdates  []OpenLoopUpdate `json:"openLoopUpdates"`
    PlayerInterests  []InterestSignal `json:"playerInterests"`
}
```

Summarize every N turns or at scene transitions. Use cheap/local models where quality is sufficient.

---

## 16. Image Generation Policy

Image generation should not be ambient.

Use images for:

- adventure cover;
- major NPC portrait;
- major location card;
- important item card;
- shareable recap;
- landing/marketing assets.

Avoid:

- generating an image every turn;
- blocking gameplay on image generation;
- random image drift;
- image-state contradiction.

Pricing policy:

```text
Free:
- no automatic image generation
- maybe starter/pregenerated art only

Paid:
- monthly image credits

Premium/Worldbuilder:
- larger image credit pool
```

Image generation should be treated as a separate quota because it has separate economics.

---

## 17. Builder Mode Must Be Protected

Builder mode is a token bonfire.

Users will happily generate:

- characters;
- worlds;
- full campaigns;
- factions;
- NPC packs;
- magic items;
- maps;
- images;
- adventure variants;

and then never play them.

Separate play quota from builder quota.

Example:

```text
Free Play
- 25 adventure actions/day
- generous Ask DM

Free Builder
- 1 character/day
- 1 small adventure seed/week
- no full campaign generation
- no bulk NPC generation
```

Builder mode should become a monetization wedge early.

---

## 18. BYO API Key / Tinkerer Mode

Offer a power-user option:

```text
Use Clankers credits
or
Bring your own model key
```

This is not for everyone, but it fits likely early adopters:

- developers;
- AI nerds;
- forever-DMs;
- solo RPG power users;
- people who want high limits;
- people who want model control.

BYO users can get:

- higher limits;
- experimental models;
- debug mode;
- custom routing;
- local/Ollama routing;
- export/import tools.

Make clear:

```text
When using your own provider key, your usage may be billed by that provider.
```

Do not make BYO the default mainstream path, but it is an excellent early pressure valve.

---

## 19. Early Monetization Philosophy

Monetization should happen early, not because the product is “done,” but because AI usage has real marginal cost.

The goal is not to maximize revenue immediately. The goal is to validate:

1. People want this.
2. People come back.
3. People value sessions enough to pay.
4. Heavy users do not destroy the unit economics.
5. Builder features create willingness to pay.

Avoid waiting for perfect PMF before pricing. With AI products, “free usage” can lie.

A free user burning 300 turns/day may be engagement. It may also be an economic sinkhole.

---

## 20. Suggested Early Pricing Shape

### Free

For curious players.

```text
- starter adventures
- daily adventure action quota
- generous Ask DM
- limited custom character generation
- limited adventure seed generation
- no automatic image generation
- limited memory depth
```

### Adventurer

For regular solo players.

```text
- higher monthly action pool
- more campaigns
- richer memory
- more custom characters
- more procedural expansion
- limited image credits
- richer narration options
```

### Worldbuilder

For DMs and creators.

```text
- adventure builder
- reusable NPC/location/faction tools
- exportable scenario docs
- higher generation quotas
- more image credits
- campaign bible tools
- playtest mode
```

### Tinkerer / BYO

For technical users.

```text
- bring your own API key
- local/Ollama configuration
- advanced routing controls
- debug traces
- model comparison
- export/import
```

The exact prices come later. The segmentation should be reflected in architecture now.

---

## 21. Quota Design

Do not expose raw tokens to normal users. Use product concepts.

Possible quota units:

```text
Adventure Actions
Builder Credits
Image Credits
Campaign Slots
Memory Depth
Procedural Branches
```

### Adventure Actions

Turn-terminating actions.

Includes:

- Act;
- Say that resolves a meaningful social move;
- combat turns;
- search attempts;
- travel moves;
- adjudicated actions.

### Ask DM

Separate generous allowance or soft rate limit.

### Builder Credits

Used for:

- generating adventure seeds;
- NPC packs;
- faction webs;
- items;
- scene drafts;
- encounter drafts.

### Image Credits

Separate.

### Procedural Branches

Used when the player goes significantly off prepared content.

This is important because elastic runtime may be one of the most expensive and valuable features.

---

## 22. Budget-Aware Degradation

When a free user is near a quota or the system is overloaded, degrade gracefully.

Options:

- shorter narration;
- cheaper model only;
- fewer critic passes;
- no large procedural expansion;
- delay builder generation;
- offer recap/save point;
- suggest continuing tomorrow;
- ask user to upgrade for rich mode.

Example UX:

```text
You’re near today’s free adventure limit. I can keep the scene concise and help you reach a save point, or you can continue with more actions on Adventurer.
```

Do not suddenly hard-stop mid-combat if avoidable.

---

## 23. Instrumentation

Track cost at the use-case level.

Required metrics:

```text
cost_per_session
cost_per_turn
cost_per_adventure_action
cost_per_dm_inquiry
cost_per_user_day
cost_by_provider
cost_by_model
cost_by_use_case
input_tokens_by_use_case
output_tokens_by_use_case
latency_by_provider
escalation_rate
local_model_success_rate
schema_failure_rate
retry_rate
contract_violation_rate
procedural_expansion_frequency
image_generation_frequency
free_user_daily_cost
paid_user_margin
builder_credit_burn_rate
```

The first time you discover:

```text
Procedural expansion = 8% of calls, 55% of cost
```

you will know exactly where to optimize.

---

## 24. Cost Event Logging

Every model call should emit a cost event.

```go
type ModelCostEvent struct {
    ID           string       `json:"id"`
    UserID       string       `json:"userId"`
    CampaignID   string       `json:"campaignId,omitempty"`
    TurnID       string       `json:"turnId,omitempty"`
    UseCase      ModelUseCase `json:"useCase"`
    Provider     string       `json:"provider"`
    Model        string       `json:"model"`
    InputTokens  int          `json:"inputTokens"`
    OutputTokens int          `json:"outputTokens"`
    CostUSD      float64      `json:"costUsd"`
    LatencyMS    int          `json:"latencyMs"`
    Success      bool         `json:"success"`
    ErrorType    string       `json:"errorType,omitempty"`
    CreatedAt    time.Time    `json:"createdAt"`
}
```

This should be queryable by:

- user;
- campaign;
- model;
- provider;
- use case;
- plan;
- date.

Cost observability is reliability observability.

---

## 25. PMF Testing Without Economic Self-Deception

Free traffic can answer:

- Is the concept interesting?
- Do users understand the loop?
- Do they come back?
- Do they complete starter adventures?
- Do they use Ask DM?
- Do they care about custom adventures?

Free traffic cannot fully answer:

- Will users pay?
- Can heavy usage be profitable?
- Is builder mode worth money?
- Is image generation a feature or distraction?
- Are long campaigns economically viable?

So test payment early.

Low-friction monetization options:

```text
- paid early access
- tip/supporter tier
- $5/month founder plan
- one-time adventure pack
- builder credits
- image credit packs
- BYO key mode
```

The point is not immediate revenue maximization. The point is to prevent false-positive PMF from free-token enthusiasm.

---

## 26. Recommended Near-Term Implementation Plan

### Phase 1: Cost Observability

- Add `ModelCostEvent`.
- Track every model call.
- Add cost by use case.
- Add estimated cost per session.
- Add dashboard/admin query.

### Phase 2: Model Router

- Implement provider abstraction.
- Add config-driven model assignment.
- Support at least:
  - current Gemini path;
  - Bedrock path;
  - Ollama path;
  - one fallback provider.

### Phase 3: Local/Ollama Experiments

- Run evals for intent classification.
- Run evals for contract matching.
- Run evals for summarization.
- Compare local vs cheap hosted.
- Route only when evals prove reliability.

### Phase 4: Interaction Quotas

- Split Ask DM from adventure actions.
- Add free daily action limit.
- Add builder credit limit.
- Add image credit placeholder.
- Add procedural expansion tracking.

### Phase 5: Monetization Hooks

- Add plan model.
- Add usage ledger.
- Add upgrade surfaces.
- Add BYO API key option for Tinkerer mode.
- Add paid founder tier or early access tier.

### Phase 6: Optimization

- Cache common Ask DM responses.
- Precompute scene affordances.
- Template dice/rules/state events.
- Compress summaries with cheap/local models.
- Add confidence-based escalation.

---

## 27. Recommended Architecture Additions

### Plan Model

```go
type PlanName string

const (
    PlanFree         PlanName = "free"
    PlanAdventurer   PlanName = "adventurer"
    PlanWorldbuilder PlanName = "worldbuilder"
    PlanTinkerer     PlanName = "tinkerer"
)

type UserPlan struct {
    UserID                string   `json:"userId"`
    Plan                  PlanName `json:"plan"`
    AdventureActionsDay    int     `json:"adventureActionsDay"`
    DMInquiriesDay         int     `json:"dmInquiriesDay"`
    BuilderCreditsMonth    int     `json:"builderCreditsMonth"`
    ImageCreditsMonth      int     `json:"imageCreditsMonth"`
    ProceduralBranchesDay  int     `json:"proceduralBranchesDay"`
    RichNarration          bool    `json:"richNarration"`
    BYOKeysEnabled         bool    `json:"byoKeysEnabled"`
}
```

### Usage Ledger

```go
type UsageEvent struct {
    ID         string    `json:"id"`
    UserID     string    `json:"userId"`
    CampaignID string    `json:"campaignId,omitempty"`
    EventType  string    `json:"eventType"`
    Quantity   int       `json:"quantity"`
    CostClass  CostClass `json:"costClass"`
    CostUSD    float64   `json:"costUsd"`
    CreatedAt  time.Time `json:"createdAt"`
}
```

### BYO Provider Key

```go
type UserProviderKey struct {
    ID        string    `json:"id"`
    UserID    string    `json:"userId"`
    Provider  string    `json:"provider"`
    KeyRef    string    `json:"keyRef"` // encrypted secret reference
    Enabled   bool      `json:"enabled"`
    CreatedAt time.Time `json:"createdAt"`
}
```

Do not store provider keys in plaintext.

---

## 28. Product Messaging Around Limits

Do not describe limits in raw technical terms.

Bad:

```text
You have exceeded 100,000 tokens.
```

Better:

```text
You’ve used today’s free adventure actions.
```

Bad:

```text
Procedural expansion unavailable.
```

Better:

```text
Following that thread will create a new branch of the adventure. Free accounts get a limited number of new branches each day.
```

Bad:

```text
Image quota exhausted.
```

Better:

```text
You’re out of image credits for this month, but you can keep playing normally.
```

Always make clear that play can continue where possible.

---

## 29. Strategic Takeaways

1. **Daily free turns are necessary but not sufficient.**  
   The system needs cost classes and use-case-specific routing.

2. **Ask DM should be generous.**  
   It improves gameplay and reduces expensive misfires.

3. **Builder mode is dangerous.**  
   It needs separate quotas and early monetization.

4. **Images should be separate.**  
   They are costly garnish, not core gameplay.

5. **Ollama is worth integrating early.**  
   Not because it replaces all hosted models, but because it can absorb boring high-volume tasks and support power users.

6. **Provider free tiers are subsidies, not strategy.**  
   Google’s free tier is wonderful until it is not.

7. **Model routing must be config-driven.**  
   Vendor economics will change.

8. **Cost observability is a product requirement.**  
   You cannot optimize what you cannot attribute.

9. **Monetization should happen early.**  
   Free-token enthusiasm can look like PMF and still bankrupt the product.

10. **The product should feel generous, not economically reckless.**  
    Let users ask questions and play starter content, but meter the expensive magic.

---

## 30. Final Principle

The Clankers and Kobolds runtime should be both imaginative and economically honest.

> The imagination is chaotic good.  
> The machinery is fair.  
> The token budget is real.
