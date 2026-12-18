# Model Economics, Auth & Routing — Scoreboard

> Each slice is a vertical deliverable. An agent picks up a slice, reads this file + the linked context pointers, hydrates what it needs, and builds.
> Status: `[ ]` = not started, `[~]` = in progress, `[x]` = done

Spec: [model-economics-and-routing.md](model-economics-and-routing.md)

Prior work (Elastic Runtime slices E1–E7): complete.

---

## Slice Dependency Graph

```
M1 ──→ M2 ──→ M4 ──→ M5
 │      │
 │      └──→ M3
 │
 └──→ M6

A1 ──→ A2 ──→ A3 ──→ A4

A1 + M2 ──→ Q1 ──→ Q2
```

- **M1** (Model Router) is the routing foundation — replaces single-provider injection
- **M2** (Cost Observability) needs M1 — wraps router to log every call
- **M3** (Ollama Provider) needs M2 — new provider wired into router
- **M4** (Turn Complexity) needs M2 — classifies turns to inform routing
- **M5** (Escalation) needs M4 — confidence-based model upgrades
- **M6** (Context & Cache) can start after M1 — reduces token spend independently
- **A1** (User Model) is the auth foundation — standalone
- **A2** (Auth Endpoints) needs A1 — register/login/session
- **A3** (Ownership) needs A2 — ties campaigns to users
- **A4** (Frontend Auth) needs A3 — login UI, protected routes
- **Q1** (Plans & Quotas) needs A1 + M2 — plan model, usage ledger
- **Q2** (Quota Enforcement) needs Q1 — middleware + frontend display

---

## M1 — Model Router Foundation

**Goal:** Replace direct `llm.Provider` injection with a use-case-aware `ModelRouter` that selects the provider+model per task. All 8 LLM call sites route through it. Existing providers (OpenAI, Anthropic, Google, Fallback) become backend options the router dispatches to.

### M1a — Router interface and domain types `[x]`

- Add `ModelUseCase` enum: `intent`, `dm_inquiry`, `adjudication`, `narration`, `npc_dialogue`, `expansion`, `summary`, `critic`, `embedding`
- Add `ModelCapability` enum: `json`, `tool_use`, `long_context`, `creative`, `cheap`, `fast`, `local`
- Add `ModelRequest` struct (use case, system prompt, user prompt, schema, max tokens, temperature, required caps, max cost)
- Add `ModelResponse` struct (text, JSON bytes, model, provider, input/output tokens, cost USD, latency ms)
- Add `ModelRouter` interface: `Complete(ctx, ModelRequest) (ModelResponse, error)`
- Place in `internal/services/llm/router.go` alongside existing provider code

**Context pointers:** Spec §7

### M1b — Config-driven model assignment `[x]`

- Add `RouteConfig` struct: maps each `ModelUseCase` to primary provider+model, fallback, and max cost
- Load from YAML file (`config/models.yaml`) with env-var overrides
- Default config that maps all use cases to current `LLM_PROVIDER` / fallback chain (backward-compatible)
- Router constructor: `NewModelRouter(providers map[string]Provider, routes map[ModelUseCase]RouteConfig) ModelRouter`

**Context pointers:** Spec §8

### M1c — Swap all call sites to router `[x]`

- Change `intent.Parser` to accept `ModelRouter` instead of `llm.Provider`; tag calls as `UseIntent`
- Change `adjudication.Adjudicator` → `UseAdjudication`
- Change `narration.Narrator` → `UseNarration`
- Change `memory.Service` → `UseSummary`
- Change `inquiry.Service` → `UseDMInquiry`
- Change `gmchat.Service` → `UseNPCDialogue`
- Change `boundary.Detector` → `UseCritic`
- Change `expansion.Proposer` → `UseExpansion`
- Update `routes.go` to construct router and inject it everywhere
- All existing behavior preserved — router dispatches to same providers, just via use-case config

**Context pointers:** Spec §6.1

### M1d — Tests: router dispatches correctly `[x]`

- Test: router selects primary provider for a given use case
- Test: router falls back when primary returns error
- Test: router respects max-cost config (rejects if estimated cost exceeds limit)
- Test: default config routes all use cases to the existing provider chain
- Test: all 8 services still function after the swap (compile + existing tests pass)

---

## M2 — Cost Observability

**Goal:** Every model call emits a `ModelCostEvent` to the database. Per-turn, per-session, and per-use-case cost is queryable. Token counts (already extracted by providers) are finally persisted.

### M2a — Cost event domain types and storage `[x]`

- Add `ModelCostEvent` struct: id, user_id (nullable until auth), campaign_id, turn_id, use_case, provider, model, input_tokens, output_tokens, cost_usd, latency_ms, success, error_type, created_at
- Add `model_cost_events` table + migration
- Add `CostEventRepo` interface: `Record(ctx, *ModelCostEvent) error`, `ListByCampaign(ctx, campaignID) ([]ModelCostEvent, error)`, `SumByCampaign(ctx, campaignID) (CostSummary, error)`, `SumByUseCase(ctx, campaignID) (map[ModelUseCase]CostSummary, error)`
- Postgres repo implementation

**Context pointers:** Spec §24

### M2b — Cost-logging router wrapper `[x]`

- `LoggingRouter` wraps any `ModelRouter` — records a `ModelCostEvent` after every `Complete` call
- Calculates `cost_usd` from token counts using a provider+model pricing table (hardcoded initially, config later)
- Measures latency via `time.Since`
- On error: still records event with `success=false` and `error_type`
- Wire `LoggingRouter` around the base router in `routes.go`

**Context pointers:** Spec §23, §24

### M2c — Cost query endpoint and debug UI `[x]`

- `GET /api/campaigns/:id/costs` → returns cost summary (total, by use case, by model)
- `GET /api/campaigns/:id/costs/events` → returns recent cost events (paginated)
- Add "Costs" tab to DebugPanel showing per-use-case breakdown and total session cost
- Frontend types for cost summary and events

**Context pointers:** Spec §23

### M2d — Tests: cost tracking `[x]`

- Test: every model call produces a cost event in the DB
- Test: cost summary aggregates correctly by use case
- Test: failed calls are recorded with error info
- Test: latency is measured and recorded
- Test: existing turn flow still works with logging wrapper

---

## M3 — Ollama Provider

**Goal:** Add Ollama as a local model provider. Can be used for intent classification, contract matching, summaries, and critic passes. Integrated into the router as a first-class provider option.

### M3a — Ollama provider implementation `[x]`

- Add `OllamaProvider` struct implementing `llm.Provider`
- HTTP client for Ollama `/api/generate` endpoint
- Support `format: "json"` for structured output
- Map `CompletionRequest` fields to Ollama request (model, system, prompt, temperature, options)
- Extract token counts from Ollama response (`prompt_eval_count`, `eval_count`)
- Health check: `GET /api/tags` to verify Ollama is running and model is loaded
- Configurable base URL (default `http://localhost:11434`)

**Context pointers:** Spec §9.2

### M3b — Ollama in router config `[x]`

- Add `ollama` as a recognized provider in router config
- Config format: `ollama:model_name` (e.g., `ollama:qwen2.5:3b-instruct`)
- Auto-detect Ollama availability at startup; skip if not running
- Example config routing `intent` and `critic` use cases to Ollama with hosted fallback

**Context pointers:** Spec §8, §9.1

### M3c — Tests: Ollama provider `[x]`

- Test: Ollama provider sends correct request format (mock HTTP)
- Test: JSON mode enables `format: "json"` in request
- Test: token counts extracted from response
- Test: health check detects running/stopped Ollama
- Test: router falls back to hosted provider when Ollama is unavailable

---

## M4 — Turn Complexity Classification

**Goal:** Classify turn complexity early in the pipeline so the router can select cheaper models for trivial/simple turns and reserve expensive models for complex/expansion turns.

### M4a — Complexity domain types `[x]`

- Add `TurnComplexity` enum: `trivial`, `simple`, `adjudicated`, `complex`, `expansion`
- Add `CostClass` enum: `freeish`, `cheap`, `normal`, `expensive`, `very_expensive`
- Add `CostEstimate` struct: cost_class, reason, expected_calls, max_budget_usd
- Add complexity-to-default-model-tier mapping

**Context pointers:** Spec §4, §5

### M4b — Complexity classifier `[x]`

- Lightweight classifier that runs before the full turn pipeline
- Uses deterministic heuristics first (known action verbs, entity references, exit references)
- Falls back to cheap/local model call if heuristics are inconclusive
- Returns `TurnComplexity` + `CostEstimate`
- Wire into orchestrator between input parsing and intent classification

**Context pointers:** Spec §5

### M4c — Complexity-aware routing `[x]`

- Router accepts optional `TurnComplexity` on `ModelRequest`
- When set, router can downgrade model tier for trivial/simple turns
- Config maps: `adjudication.trivial → cheap_model`, `adjudication.complex → strong_model`
- Log complexity classification in cost events

**Context pointers:** Spec §5, §6.1

### M4d — Tests: complexity classification `[x]`

- Test: "I pick up the lantern" → trivial
- Test: "I pick the lock quietly" → adjudicated
- Test: "I deceive the guards while my ally flanks" → complex
- Test: "I abandon the dungeon and follow the mule driver" → expansion
- Test: trivial turn uses cheaper model than complex turn

---

## M5 — Escalation & Confidence

**Goal:** Cheap models can signal low confidence. The router automatically retries with a stronger model when confidence is low or output is invalid.

### M5a — Confidence and escalation types `[x]`

- Add `RoutedResult[T]` generic struct: result, provider, model, confidence, escalated, escalation_reason
- Add escalation triggers: low confidence, JSON parse failure, enum validation failure, schema mismatch
- Add escalation config: max retries, escalation model tier

**Context pointers:** Spec §10

### M5b — Escalation logic in router `[x]`

- After primary model call, validate JSON structure if schema was requested
- If validation fails or model returns confidence < threshold, retry with fallback model
- Record both attempts as cost events (original + escalation)
- Return `escalated: true` with reason in response metadata

**Context pointers:** Spec §10

### M5c — Tests: escalation `[x]`

- Test: invalid JSON from cheap model triggers escalation to stronger model
- Test: escalation records two cost events
- Test: successful primary call does not escalate
- Test: max retries prevents infinite escalation loop

---

## M6 — Context Compression & Caching

**Goal:** Reduce token spend by caching scene summaries, precomputing affordances, and keeping context windows lean. Does not require auth.

### M6a — Structured context builder `[x]`

- Replace ad-hoc string concatenation in each service with a `ContextBuilder` that assembles turn context
- Components: recent turn window, structured state, current scene, nearby entities, active contracts, relevant open loops, retrieved memories, character state
- Max context budget per use case (configurable)
- Truncate oldest messages first when over budget

**Context pointers:** Spec §15

### M6b — Scene precomputation `[x]`

- On scene load, precompute and cache: obvious visible facts, interactable objects, possible exits, available NPCs, likely checks, tone/style hints
- Store as `SceneCache` in memory (or Redis later)
- Many Ask DM calls become retrieval + small synthesis instead of full LLM call
- Cache invalidated on state mutation within scene

**Context pointers:** Spec §12

### M6c — Narration length control `[x]`

- Add `NarrationVerbosity` setting: `terse`, `balanced`, `rich`
- Inject verbosity hint into narrator system prompt
- Default to `balanced`; `terse` reduces output tokens ~40%
- Store as campaign-level or user-level preference

**Context pointers:** Spec §13, §14

### M6d — Tests: context and caching `[x]`

- Test: context builder respects max token budget
- Test: scene cache returns precomputed facts
- Test: cache invalidated after state mutation
- Test: terse narration produces shorter output than rich

---

## A1 — User Model & Storage

**Goal:** Introduce users to the system. Minimal viable auth: email/password accounts, bcrypt hashing, session tokens. No OAuth yet.

### A1a — User domain types `[x]`

- Add `User` struct: id (uuid), email, display_name, password_hash, plan (default: free), created_at, updated_at
- Add `Session` struct: id (uuid), user_id, token (random 256-bit), expires_at, created_at
- Place in `internal/domain/user.go`

### A1b — User database schema `[x]`

- Migration: `users` table (id, email UNIQUE, display_name, password_hash, plan, created_at, updated_at)
- Migration: `sessions` table (id, user_id FK, token UNIQUE, expires_at, created_at)
- Index on `sessions.token` for fast lookup
- Index on `users.email` for login lookup

### A1c — User and session repositories `[x]`

- `UserRepo` interface: `Create(ctx, *User) error`, `GetByID(ctx, id) (*User, error)`, `GetByEmail(ctx, email) (*User, error)`, `UpdatePlan(ctx, id, plan) error`
- `SessionRepo` interface: `Create(ctx, *Session) error`, `GetByToken(ctx, token) (*Session, error)`, `Delete(ctx, id) error`, `DeleteExpired(ctx) error`
- Postgres implementations
- Password hashing via `golang.org/x/crypto/bcrypt`

### A1d — Tests: user storage `[x]`

- Test: create user with hashed password
- Test: duplicate email rejected
- Test: session created and retrievable by token
- Test: expired session not returned
- Test: password verification works

---

## A2 — Auth Endpoints & Middleware

**Goal:** Register, login, logout endpoints. Auth middleware extracts user from session token. Unauthenticated requests to protected routes get 401.

### A2a — Auth handler `[x]`

- `POST /api/auth/register` — email, display_name, password → creates user + session, returns token
- `POST /api/auth/login` — email, password → validates, creates session, returns token
- `POST /api/auth/logout` — deletes session
- `GET /api/auth/me` — returns current user profile
- Token sent via `Authorization: Bearer <token>` header

### A2b — Auth middleware `[x]`

- Gin middleware: extracts Bearer token, looks up session, injects `User` into gin context
- `RequireAuth()` middleware: returns 401 if no valid session
- `OptionalAuth()` middleware: injects user if present, continues if not
- Helper: `GetUser(c *gin.Context) *domain.User`

### A2c — Route protection `[x]`

- Apply `RequireAuth()` to: POST /turns, POST /dm-inquiries, POST /gm-chat, POST /modules/import, all dev endpoints
- Apply `OptionalAuth()` to: GET /campaigns (list), GET /scenes, GET /characters
- Auth routes (`/api/auth/*`) are unprotected
- Existing functionality works for authenticated users exactly as before

### A2d — Tests: auth flow `[x]`

- Test: register creates user and returns valid token
- Test: login with correct password succeeds
- Test: login with wrong password returns 401
- Test: protected route with valid token succeeds
- Test: protected route without token returns 401
- Test: logout invalidates session

---

## A3 — Campaign Ownership

**Goal:** Campaigns belong to users. Users can only see and modify their own campaigns. Module import creates campaigns owned by the importing user.

### A3a — Add user_id to campaigns `[x]`

- Migration: add `user_id` column to `campaigns` table (nullable initially for existing data)
- Update `Campaign` domain struct with `UserID string`
- Update `CampaignRepo.Create` to accept user_id
- Update module loader to set user_id on created campaign
- Backfill migration: assign orphan campaigns to a default/admin user or leave nullable

### A3b — Enforce ownership in handlers `[x]`

- `GET /api/campaigns` returns only the current user's campaigns
- `GET /api/campaigns/:id/*` checks ownership (403 if not owner)
- Turn submission, DM inquiry, GM chat: verify character belongs to user's campaign
- Module import: sets `user_id` from authenticated user

### A3c — Tests: ownership `[x]`

- Test: user A cannot see user B's campaigns
- Test: user A cannot submit turns to user B's campaign
- Test: module import creates campaign owned by importing user
- Test: unauthenticated list returns empty (or 401)

---

## A4 — Frontend Auth

**Goal:** Login and registration UI. Auth state persisted in localStorage. Protected routes redirect to login. Campaign list scoped to user.

### A4a — Auth state and API `[x]`

- Add auth API methods: `register`, `login`, `logout`, `getMe`
- Auth context/hook: `useAuth()` returns `{ user, token, login, register, logout, loading }`
- Store token in localStorage; attach to all API requests as Bearer token
- On app load: check stored token validity via `GET /auth/me`

### A4b — Login and register UI `[x]`

- Login page: email + password form, error display, link to register
- Register page: email + display name + password + confirm, link to login
- After successful auth: redirect to campaign select
- Minimal styling consistent with existing dark theme

### A4c — Protected routing `[x]`

- If not authenticated: show login page
- If authenticated: show campaign select → game view (existing flow)
- Logout button in header
- Display user name/email in header

### A4d — Tests: frontend auth `[x]`

- Test: login form submits to auth endpoint
- Test: failed login shows error message
- Test: successful login stores token and shows campaigns
- Test: logout clears token and returns to login

---

## Q1 — Plans & Quotas

**Goal:** Users have plans (free/adventurer/worldbuilder/tinkerer) with per-day and per-month quotas. Usage is tracked in a ledger. No enforcement yet — just tracking.

### Q1a — Plan and quota domain types `[x]`

- Add `PlanName` enum: `free`, `adventurer`, `worldbuilder`, `tinkerer`
- Add `PlanLimits` struct: adventure_actions_day, dm_inquiries_day, builder_credits_month, image_credits_month, procedural_branches_day, rich_narration (bool), byo_keys_enabled (bool)
- Add `UsageEvent` struct: id, user_id, campaign_id, event_type, quantity, cost_class, cost_usd, created_at
- Default plan limits for each tier (configurable)

**Context pointers:** Spec §20, §21, §27

### Q1b — Usage ledger `[x]`

- `usage_events` table + migration
- `UsageRepo` interface: `Record(ctx, *UsageEvent) error`, `CountToday(ctx, userID, eventType) (int, error)`, `CountThisMonth(ctx, userID, eventType) (int, error)`, `GetDailySummary(ctx, userID) (*DailySummary, error)`
- Record usage events at key points: turn submission (adventure_action), DM inquiry, module import (builder_credit), procedural expansion
- Wire into orchestrator and handlers

**Context pointers:** Spec §21, §27

### Q1c — Usage query endpoint `[x]`

- `GET /api/usage` — returns current user's daily/monthly usage vs plan limits
- `GET /api/usage/history` — recent usage events (paginated)
- Frontend: usage summary on campaign select page ("12 / 25 actions today")

**Context pointers:** Spec §21

### Q1d — Tests: usage tracking `[x]`

- Test: turn submission records adventure_action event
- Test: DM inquiry records dm_inquiry event
- Test: daily count is accurate
- Test: monthly count resets on new month
- Test: usage summary matches plan limits format

---

## Q2 — Quota Enforcement & Degradation

**Goal:** Enforce plan limits. Free users hit daily caps gracefully. Paid users get higher limits. Budget-aware degradation instead of hard stops.

### Q2a — Quota enforcement middleware `[x]`

- Middleware checks usage against plan limits before expensive operations
- Adventure action limit: checked before turn submission
- DM inquiry limit: checked before inquiry (generous limit)
- Builder limit: checked before module import / adventure generation
- Returns 429 with friendly message when over quota

**Context pointers:** Spec §22

### Q2b — Graceful degradation `[x]`

- Near-limit behavior: shorter narration, cheaper model routing, no procedural expansion
- At-limit behavior: suggest save point, offer upgrade, allow Ask DM to continue
- Never hard-stop mid-combat if avoidable
- Degradation signals passed to router (e.g., `budget: low` → force cheap models)

**Context pointers:** Spec §22

### Q2c — Frontend quota display `[x]`

- Quota bar/indicator on game view showing remaining actions
- Near-limit warning in chat: "You're near today's free adventure limit..."
- At-limit message with upgrade CTA
- Product-friendly language (not token counts)

**Context pointers:** Spec §22, §28

### Q2d — Tests: enforcement `[x]`

- Test: user at daily limit gets 429 on turn submission
- Test: Ask DM still works when adventure actions exhausted (separate quota)
- Test: near-limit routes to cheaper model
- Test: paid user has higher limits than free
- Test: degradation message is player-friendly, not technical

---

# Decision Engine (Jev) — D-series

Spec: [decision-engine-jev.md](decision-engine-jev.md)

```
D1 ──→ D2 ──→ D3 ──→ D5 ──→ D6
        │             ↑
        └──→ D4 ──────┘
```

- **D1** (Jev client) is the foundation: HTTP, retries, cost logging, recording
- **D2** (Pass 1) needs D1: turn-structure questions + Classify fallback
- **D3** (Pass 2) needs D2: per-step targets/skills/roll/difficulty/advantage
- **D4** (Go adjudicator) needs D2's types: pure rules, test-first
- **D5** (Orchestrator wiring) needs D3 + D4: `DECISION_ENGINE` switch, clarification path
- **D6** (Evals + playtest) needs D5

## D1 — Jev client `[x]`

- `internal/services/decision`: `Decider` interface, typed question/answer structs (choice, noul, score)
- `JevDecider`: `POST /v1/systemone`, bearer auth, 10s timeout, 3 retries w/ backoff on 429/529 honoring `retry-after`
- Env: `JEV_API_KEY`, `JEV_MODEL` (default `jev-1.16.0`), `JEV_BASE_URL`
- `ModelCostEvent` per call (provider `typesafe`, use case `decision`)
- `decision_requested` / `decision_answered` events; `ReplayDecider` reads them back
- Tests: request encoding, response decoding, retry behavior against `httptest` server

## D2 — Pass 1: turn structure `[x]`

- Questions: `main_action`, `bonus_action`, `moving`, `talking`, `looking`, `recalling`; canonical option order
- `state` payload: scene summary, entities, character, recent history, player say/do
- `ClassifierDecider` adapts `intent.Classify` to the same `TurnStructure`; `FallbackDecider` on transport errors
- Tests: option order is stable, classifier mapping table

## D3 — Pass 2: step details `[x]`

- Build per-step questions only for selected steps; target/destination options from scene (ID-sorted, `none`/`unclear` last)
- Skill options restricted per 2024 action table; attack mode; needs-roll; difficulty score; advantage; new-position elevated/cover
- Tests: question set per action, dynamic option lists, skill restrictions

## D4 — Go adjudicator `[x]`

- Pure `Adjudicate(decision, scene, character, contracts) → []Step` (ParsedIntent + AdjudicationPlan per step)
- DC ladder, contract/module overrides, combat free-action conversion, state-change rule table, locked exits
- Clarification policy: thresholds from `config/decision.yaml`, template vs narrator escalation
- `Mutator` gains `condition_added`/`condition_removed`; `rules.Validate` accepts all 18 skills
- Test-first

## D5 — Orchestrator wiring `[x]`

- `DECISION_ENGINE=jev|legacy` (default `jev` when key present); legacy path untouched
- Jev branch: pass 1 → clarify? → pass 2 → clarify? → adjudicate → loop steps through validate/roll/resolve/mutate → narrate once
- Narrator names `new_position` zones; brief-speech instruction in combat
- Tests: orchestrator with fake Decider covers multi-step turn, clarification, fallback

## D6 — Evals + playtest `[~]`

- `-tags llmeval` Jev eval set incl. `chapel_under_blackpine` phrasings; per-question accuracy/confidence report
- Replay recorded turns as regression fixtures
- Browser playtest against Docker Postgres; tune thresholds; then delete legacy path in its own commit
- Done: live eval set (98%), first browser playtest (findings in spec §Refinements), `ReplayClient`
- Open: a replay harness that loads recorded `decision_*` events from Postgres as fixtures; more playtesting; legacy removal
