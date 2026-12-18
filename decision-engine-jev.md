# Decision Engine: Jev for Intent + Adjudication

Status: approved design, 2026-12-17. Slices: `SCOREBOARD.md` §D.

## Why

The original pipeline used two LLM calls to decide what happened on a turn:

1. `intent.Parser.Parse`: free-form intent parsing.
2. `adjudication.Adjudicator.PlanWithContracts`: the LLM chooses the resolution type, check, DC and state changes.

That predates decision models. In practice the LLM was a second, unaudited rules engine. Jev (TypeSafe AI, "System One") returns typed, calibrated answers to classification questions: pick one, yes/no, or score. That is exactly the shape of "what is the player doing and how hard is it".

New split:

| Concern | Owner |
|---|---|
| What is the player doing? Which target? Which skill? How hard? | **Jev** (typed answers + confidence) |
| Is it legal? What's the DC? Dice, success, state changes | **Go** (deterministic rules) |
| What does it look and sound like? | **LLM** (narration only) |

The architectural rule in `CLAUDE.md` still holds, with more force: *the LLM may decorate reality; it may not be the sole authority on reality.* After this change the LLM decides nothing mechanical.

## Jev facts we rely on

- Endpoint: `POST https://api.typesafe.ai/v1/systemone`, `Authorization: Bearer $JEV_API_KEY`.
- Body: `model`, `state` (the context), `questions` (a named map). Question types:
  - `choice`: `criteria` maps option name to description, max 255 options. Returns `choice`, `confidence` and `probabilities`.
  - `noul`: yes/no. Returns `noul`, the probability of yes.
  - `score`: `criteria` is an ordered list of levels. Returns a fractional `score`, `confidence` and `probabilities`.
- Pin **`jev-1.16.0`**. `jev-latest` still points at 1.14.
- Pricing: input only, $0.042/Mtok, 50% off through 2026-12-31. Output is free.
- Measured latency: about 130ms for a small request.
- Limits: 64k tokens per request and 32k per question. Errors 429/529 are retryable with backoff.
- **No documented determinism guarantee.** Jev also leans toward the first option listed. See "Reproducibility".

## Turn decision model

A turn follows the 2024 5e turn structure, plus free actions.

### Pass 1: turn structure (one Jev call)

| Question | Type | Options |
|---|---|---|
| `main_action` | choice | `attack`, `dash`, `disengage`, `dodge`, `help`, `hide`, `influence`, `magic`, `ready`, `search`, `study`, `utilize`, `none` |
| `bonus_action` | choice | `none`, `offhand_attack`, `dash`, `disengage`, `hide`, `magic` |
| `moving` | noul | Does the player move or change position? |
| `talking` | noul | Does the player speak in-world? |
| `looking` | noul | Does the player look, observe or listen? |
| `recalling` | noul | Does the player try to recall knowledge? |

Option order is fixed and canonical, and never derived from map iteration.

### Pass 2: per-step details (one Jev call, questions only for steps that exist)

Questions are keyed by step, for example `main.target` and `main.skill`. They are built only for the steps pass 1 selected:

- **Target** (`choice`): built from the scene each turn. Keys are entity, object and exit IDs, in ID-sorted order. Descriptions are name plus a short descriptor. `none` and `unclear` always come last.
- **Skill** (`choice`): restricted by action, following 2024 rules:

  | Action | Allowed |
  |---|---|
  | Influence | deception, intimidation, performance, persuasion, animal_handling |
  | Study (and `recalling`) | arcana, history, investigation, nature, religion |
  | Search (and `looking`) | insight, medicine, perception, survival |
  | Hide | stealth |
  | Utilize / improvised | all 18 skills + the 6 raw abilities |
  | Attack | n/a: an attack roll, or Athletics for grapple and shove |

- **Attack mode** (`choice`, attack only): `weapon`, `unarmed`, `grapple`, `shove`.
- **Needs roll** (`noul`): is there real uncertainty *and* a meaningful consequence for failure? Most actions should answer no.
- **Difficulty** (`score`): 0–5 on the DC ladder below.
- **Advantage** (`choice`): `normal`, `advantage`, `disadvantage`.
- **Destination** (`choice`, movement only): exits + existing zones + `new_position` + `unclear`.
- **New position is elevated / cover** (`noul` ×2, only if `new_position` is likely).

### Free actions and the action economy

- **Exploration** (`scene.InCombat == false`): no action economy. Each free action can happen at most once per turn, and each may need a check (looking → Search skills, recalling → Study skills).
- **Combat:**
  - A free `looking` or `recalling` that needs a roll **becomes** Search or Study and uses up the main action.
  - If the main action is already taken, that free action is passive only: no roll, and the narrator just reports what is obvious.
  - Talking stays free but brief: the narrator is told to keep in-world speech to a sentence or two.

### DC ladder (Go)

| Level | 0 | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|---|
| Label | very easy | easy | medium | hard | very hard | nearly impossible |
| DC | 5 | 10 | 15 | 20 | 25 | 30 |

Jev's fractional score is rounded half-up. Module-authored DCs and active DM check contracts (`DMContract.ProposedChecks`) **override** Jev's difficulty and skill.

## Go adjudicator

`internal/services/decision/adjudicate` (pure functions, no I/O). It turns a `TurnDecision` plus the scene, character and contracts into an ordered list of **resolution steps**:

1. movement, which happens before the action
2. main action
3. bonus action
4. free-action checks

Each step is a `domain.ParsedIntent` + `domain.AdjudicationPlan`, so the existing validate → roll → `state.Resolve` → `Mutator.Apply` path runs once per step unchanged.

### State-change rules (replacing LLM `stateChangesPreview`)

| Trigger (on success) | State change |
|---|---|
| Move to an exit | `scene_changed` → exit's `TargetSceneID` (locked exit → `automatic_failure` with a reason) |
| Move to an existing zone | `zone_assigned` player → zone |
| Move to `new_position` | `zone_created` (adjacent to the current zone; tagged `elevated`/`cover` per the noul answers; **narrator LLM supplies only the name**) + `zone_assigned` |
| Attack (weapon/unarmed) hit | damage is rolled by the existing step 9b; no preview change |
| Grapple success | `condition_added` target `grappled` |
| Shove success | `condition_added` target `prone` |
| Influence success | `npc_disposition_changed`, one step along hostile → suspicious → neutral → friendly (intimidation success: → `afraid`) |
| Hide success | `condition_added` player `hidden` |
| Dodge / Disengage / Dash | `condition_added` player `dodging`/`disengaged`; Dash doubles movement (narration only in v1) |
| Search/Study/look/recall | no state change; the outcome feeds narration and the clue rules |

Clue rules carry over from the old adjudicator prompt. Critical clues are never "you find nothing": failure becomes `fail_forward`.

`Mutator.Apply` gains `condition_added` and `condition_removed` support, which it lacks today. `rules.Validate` widens its skill allow-list from 8 skills to all 18. Without that, it silently clears Arcana, History and the rest.

v1 simplifications, flagged so playtesting can revisit them:
- The grapple/shove DC is the target's AC. The 2024 rule is a save vs 8 + Str + proficiency bonus, and entities don't carry save stats yet.
- Bonus actions `dash`, `disengage` and `hide` are allowed only for Rogues (Cunning Action). `offhand_attack` and `magic` are allowed for everyone.
- `ready` and `magic` resolve as `automatic_success` with narration only. Spell mechanics are out of scope.

## Uncertainty → clarification

Each question has a confidence threshold. Starting values: `main_action` 0.6, everything else 0.5.

- **Exactly one question below threshold:** a template asks "Did you mean to {top} or {second}?" using Jev's two most likely answers. No LLM call.
- **Two or more below threshold, target `unclear`, or a contradiction** (e.g. Influence aimed at an object): the narrator LLM writes a clarifying question, given the low-confidence answers as context.
- Clarification returns through the existing `RequiresClarification` path. No dice, no state change.

Thresholds live in `config/decision.yaml` so they can be tuned from playtest data without a rebuild.

## Reproducibility

1. Pin `jev-1.16.0` (`JEV_MODEL` overrides it).
2. Fixed canonical option order. Dynamic option lists are sorted by ID.
3. Every Jev request and response is appended to the turn's event log as `decision_requested` / `decision_answered`, with model, latency and tokens. A `ReplayDecider` reads them back, so recorded turns become regression fixtures and evals can replay without network calls.

## Integration

- **`internal/services/decision`**
  - `Decider` interface: `Decide(ctx, Pass1Input) → TurnStructure` and `Detail(ctx, Pass2Input) → StepDetails`.
  - `JevDecider`: an HTTP client with a 3s attempt timeout and up to 3 retries with exponential backoff on 429/529/5xx, honoring `retry-after`. Each pass has an 8s total budget, so an outage reaches the fallback quickly.
  - `ClassifierDecider`: an LLM fallback that adapts the existing constrained `intent.Classify` into the same typed answers.
  - `FallbackDecider`: Jev first, the classifier on transport or 5xx errors. Low confidence is **not** a fallback trigger; it goes to clarification.
- **Cost:** every Jev call writes a `ModelCostEvent`: provider `typesafe`, use case `decision`, model ID, tokens, USD.
- **Config:**
  - `JEV_API_KEY`, `JEV_MODEL` (default `jev-1.16.0`), `JEV_BASE_URL` (default `https://api.typesafe.ai`).
  - `DECISION_ENGINE=jev|legacy`. Defaults to `jev` when `JEV_API_KEY` is set, otherwise `legacy`.
- **Orchestrator:** steps 3–5 (parse, ambiguity, adjudicate) branch on `DECISION_ENGINE`.
  - The Jev branch runs pass 1 → clarification check → pass 2 → clarification check → Go adjudicator → loop the resolution steps through 6–9b → narrate once with all outcomes.
  - The legacy branch is untouched.
- **Removal:** the legacy `Parse`/`Adjudicator` path stays behind the switch until playtesting signs off, then is deleted in its own commit.

## Refinements from implementation and playtest

Folded into the design after live runs against `jev-1.16.0`:

- **Only intent questions ask the player.** Action, target, destination and attack mode can trigger clarification. Skill, needs-roll, difficulty and advantage are DM judgments and always take Jev's top answer. Otherwise the game would ask players "did you mean medium or hard?".
- **"In combat" means a visible hostile the player has noticed is present** (or the scene flag is set). The Chapel module never sets the flag.
- **Movement-flavored actions pool outside combat.** With no action economy, none/dash/disengage/dodge are the same thing, so their probabilities sum. Live data showed "slip out the doors" at none 0.48 / disengage 0.27 / dash 0.25. In combat they stay separate, because just-move vs. Disengage decides opportunity attacks, and the template asks "Did you mean to just move, or to disengage?".
- **Leaving through an exit resolves last.** That holds even if the exit is locked: you try the door, *then* find it locked. In playtest a shove-then-flee turn left the scene before the shove resolved, and the narrator then described the unresolved shove. Moves within the scene still resolve first. Any step skipped after leaving is reported to the narrator as "not resolved; do not narrate".
- **No enemy turns in a scene the player just left.** This applies to both engines. Opportunity attacks for leaving melee without Disengage are a follow-up.
- **Advantage needs Jev's probability ≥ 0.7.** The question asks whether circumstances *clearly* favor or hinder the player. A 0.59 lean rolls normally.
- **Search subsumes looking; Study subsumes recalling.** A turn that was both rolled Perception twice for one act.
- **Turn-scoped conditions expire** (`dodging` and `disengaged` at the player's next turn). Attacking reveals a `hidden` player.
- **Dice now honor advantage:** `2d20kh1` / `2d20kl1`. Before this change the old path recorded advantage but never rolled it.

Live eval (`TestLiveJevChapelEvals`, 16 Chapel phrasings, 50 checks): **98%**. The one miss read "the bishop's men are right behind us" as intimidation rather than deception. Each Jev pass takes about 130ms, and a full turn's decision about 200–280ms.

## Verification

1. **Unit, no network:** a fake `Decider` returns canned decisions. Tests cover the DC ladder, skill tables, contract overrides, state-change rules, combat free-action conversion, clarification thresholds, option ordering, and Jev request/response encoding against a mock HTTP server.
2. **Live evals** (`-tags llmeval`, needs `JEV_API_KEY`): phrased inputs with expected answers, including cases from `modules/chapel_under_blackpine.json`. Reports per-question accuracy and confidence.
3. **Replay:** recorded `decision_answered` events replay through the Go adjudicator as regression fixtures.
4. **Playtest:** the web app against Docker Postgres, with `DECISION_ENGINE=jev`.
