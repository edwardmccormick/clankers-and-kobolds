# AI Adventure Generator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a three-tier LLM pipeline (Planner → Scene Builder → Assembler) that generates complete adventure modules from free-text descriptions, with a full structured editor UI for review and modification before import.

**Architecture:** A new `adventuregen` Go service implements the pipeline: the Planner call produces a campaign skeleton with complexity-tagged scenes, parallel Scene Builder calls flesh out each scene (or batch of simple scenes), and the Assembler stitches outputs into valid `domain.Module` JSON. A new API endpoint streams progress events via SSE. The frontend adds an AI prompt step before the existing `AdventureBuilder` editor, which becomes the review/edit step.

**Tech Stack:** Go + Gin (backend), React + TypeScript (frontend), existing LLM `ModelRouter` with two new use cases (`adventure_planner`, `adventure_builder`), SSE for progress streaming.

---

## File Structure

### Backend (new files)
- `services/game-api/internal/services/adventuregen/planner.go` — Planner LLM call: takes user prompt, returns campaign skeleton with scene complexity tags
- `services/game-api/internal/services/adventuregen/builder.go` — Scene Builder LLM call: takes skeleton scene(s), returns full `ModuleScene` data
- `services/game-api/internal/services/adventuregen/assembler.go` — Stitches planner + builder outputs into valid `domain.Module`, resolves cross-scene slugs
- `services/game-api/internal/services/adventuregen/types.go` — Planner output types (skeleton, scene brief, complexity flag)
- `services/game-api/internal/services/adventuregen/pipeline.go` — Orchestrates the full pipeline with progress callbacks
- `services/game-api/internal/services/adventuregen/planner_test.go` — Planner JSON parsing tests
- `services/game-api/internal/services/adventuregen/builder_test.go` — Builder JSON parsing tests
- `services/game-api/internal/services/adventuregen/assembler_test.go` — Assembler stitching and slug resolution tests
- `services/game-api/internal/services/adventuregen/pipeline_test.go` — Full pipeline integration test with mock router
- `services/game-api/internal/api/handlers/adventuregen.go` — SSE endpoint handler for adventure generation

### Backend (modified files)
- `services/game-api/internal/services/llm/router.go` — Add `UseAdventurePlanner` and `UseAdventureBuilder` use case constants
- `services/game-api/internal/services/llm/logging_router.go` — Add GPT-5.5 pricing entry
- `services/game-api/config/models.yaml` — Add `adventure_planner` and `adventure_builder` route configs
- `services/game-api/internal/api/routes.go` — Wire adventuregen handler and routes

### Frontend (new files)
- `apps/web/src/components/AdventureWizard.tsx` — Three-step wizard: AI prompt → editor → approve
- `apps/web/src/lib/adventureGenApi.ts` — SSE client for `/api/adventures/generate`

### Frontend (modified files)
- `apps/web/src/components/CampaignSelect.tsx` — "Create New Adventure" button opens `AdventureWizard` instead of `AdventureBuilder` directly
- `apps/web/src/components/AdventureBuilder.tsx` — Accept optional `initialModule` prop to pre-fill from AI generation; export form type interfaces for reuse
- `apps/web/src/lib/api.ts` — No changes needed (existing `importModule` used as-is)

---

### Task 1: Add LLM Use Case Constants and Model Routing

**Files:**
- Modify: `services/game-api/internal/services/llm/router.go:9-20`
- Modify: `services/game-api/internal/services/llm/logging_router.go:82-96`
- Modify: `services/game-api/config/models.yaml`

- [ ] **Step 1: Add use case constants**

In `services/game-api/internal/services/llm/router.go`, add after the existing constants (after line 20):

```go
UseAdventurePlanner ModelUseCase = "adventure_planner"
UseAdventureBuilder ModelUseCase = "adventure_builder"
```

- [ ] **Step 2: Add GPT-5.5 pricing**

In `services/game-api/internal/services/llm/logging_router.go`, add inside the `defaultPricing()` map:

```go
"gpt-5.5":                       {InputPer1M: 2.00, OutputPer1M: 8.00},
"gpt-5.5-mini":                  {InputPer1M: 0.30, OutputPer1M: 1.20},
```

- [ ] **Step 3: Add model routing config**

Append to `services/game-api/config/models.yaml`:

```yaml
  adventure_planner:
    primary: openai:gpt-5.5
    fallback: anthropic:claude-sonnet-4-5-20250514
    second_fallback: google:gemini-2.5-pro-preview-06-05
    max_cost_usd: 0.05

  adventure_builder:
    primary: openai:gpt-5.5
    fallback: google:gemini-2.0-flash
    second_fallback: anthropic:claude-haiku-4-5-20251001
    max_cost_usd: 0.02
```

- [ ] **Step 4: Build to verify**

Run: `cd services/game-api && go build ./...`
Expected: clean build, no errors.

- [ ] **Step 5: Commit**

```bash
git add services/game-api/internal/services/llm/router.go services/game-api/internal/services/llm/logging_router.go services/game-api/config/models.yaml
git commit -m "feat: add adventure_planner and adventure_builder LLM use cases and routing"
```

---

### Task 2: Define Planner Output Types

**Files:**
- Create: `services/game-api/internal/services/adventuregen/types.go`

- [ ] **Step 1: Write the types file**

```go
package adventuregen

import "github.com/tedmccormick/referee-loop/services/game-api/internal/domain"

// PlannerOutput is the structured output from the Planner LLM call.
type PlannerOutput struct {
	Slug       string              `json:"slug"`
	Campaign   domain.ModuleCampaign `json:"campaign"`
	Characters []CharacterBrief    `json:"characters"`
	Scenes     []SceneBrief        `json:"scenes"`
	Batches    []SceneBatch        `json:"batches"`
}

type CharacterBrief struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Ancestry  string `json:"ancestry"`
	ClassName string `json:"className"`
	Level     int    `json:"level"`
	Role      string `json:"role"`
	StartingScene string `json:"startingScene"`
}

type SceneBrief struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Summary     string   `json:"summary"`
	Complexity  string   `json:"complexity"` // "simple" or "elaborate"
	ZoneCount   int      `json:"zoneCount"`
	EntityCount int      `json:"entityCount"`
	Connections []string `json:"connections"` // slugs of connected scenes
}

// SceneBatch groups scenes that should be generated together in one LLM call.
type SceneBatch struct {
	SceneSlugs []string `json:"sceneSlugs"`
	UseElaborate bool   `json:"useElaborate"` // true = use frontier model
}

// BuilderOutput is the structured output from a single Scene Builder call.
type BuilderOutput struct {
	Scenes     []domain.ModuleScene      `json:"scenes"`
	Characters []domain.CharacterTemplate `json:"characters,omitempty"`
}

// ProgressEvent is sent to the frontend via SSE during generation.
type ProgressEvent struct {
	Stage     string `json:"stage"`     // "planning", "building", "assembling", "done", "error"
	Message   string `json:"message"`
	Progress  int    `json:"progress"`  // 0-100
	BatchIdx  int    `json:"batchIdx,omitempty"`
	BatchTotal int   `json:"batchTotal,omitempty"`
}
```

- [ ] **Step 2: Build to verify**

Run: `cd services/game-api && go build ./...`
Expected: clean build.

- [ ] **Step 3: Commit**

```bash
git add services/game-api/internal/services/adventuregen/types.go
git commit -m "feat: add adventure generator types for planner/builder pipeline"
```

---

### Task 3: Implement the Planner

**Files:**
- Create: `services/game-api/internal/services/adventuregen/planner.go`
- Test: `services/game-api/internal/services/adventuregen/planner_test.go`

- [ ] **Step 1: Write the planner test**

```go
package adventuregen

import (
	"encoding/json"
	"testing"
)

func TestParsePlannerOutput(t *testing.T) {
	raw := `{
		"slug": "goblin-caves",
		"campaign": {
			"title": "The Goblin Caves",
			"genre": "fantasy",
			"ruleset": "mvp_fantasy",
			"strictness": "balanced",
			"tone": {"grit": 5, "humor": 4, "lethality": 6, "heroism": 7},
			"tableConfig": {"violence": "standard", "puzzleDiff": "medium", "failureStyle": "consequential", "npcVerbosity": "natural"}
		},
		"characters": [
			{"slug": "thorgrim", "name": "Thorgrim Ironforge", "ancestry": "Dwarf", "className": "Fighter", "level": 3, "role": "tank", "startingScene": "tavern"}
		],
		"scenes": [
			{"slug": "tavern", "title": "The Rusty Flagon", "summary": "A run-down tavern at the edge of town.", "complexity": "simple", "zoneCount": 2, "entityCount": 3, "connections": ["forest_path"]},
			{"slug": "forest_path", "title": "Forest Path", "summary": "A winding path through dark woods.", "complexity": "simple", "zoneCount": 2, "entityCount": 1, "connections": ["tavern", "cave_entrance"]},
			{"slug": "cave_entrance", "title": "Cave Entrance", "summary": "The maw of a dark cave.", "complexity": "elaborate", "zoneCount": 4, "entityCount": 5, "connections": ["forest_path"]}
		],
		"batches": [
			{"sceneSlugs": ["tavern", "forest_path"], "useElaborate": false},
			{"sceneSlugs": ["cave_entrance"], "useElaborate": true}
		]
	}`

	var out PlannerOutput
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("parse planner output: %v", err)
	}

	if out.Slug != "goblin-caves" {
		t.Errorf("slug = %q, want goblin-caves", out.Slug)
	}
	if out.Campaign.Title != "The Goblin Caves" {
		t.Errorf("title = %q, want 'The Goblin Caves'", out.Campaign.Title)
	}
	if len(out.Characters) != 1 || out.Characters[0].Name != "Thorgrim Ironforge" {
		t.Errorf("characters = %v", out.Characters)
	}
	if len(out.Scenes) != 3 {
		t.Errorf("scene count = %d, want 3", len(out.Scenes))
	}
	if out.Scenes[2].Complexity != "elaborate" {
		t.Errorf("cave complexity = %q, want elaborate", out.Scenes[2].Complexity)
	}
	if len(out.Batches) != 2 {
		t.Errorf("batch count = %d, want 2", len(out.Batches))
	}
	if out.Batches[0].UseElaborate {
		t.Error("first batch should not use elaborate model")
	}
	if !out.Batches[1].UseElaborate {
		t.Error("second batch should use elaborate model")
	}
}

func TestBuildPlannerPrompt(t *testing.T) {
	prompt := buildPlannerPrompt("A dark horror adventure in a haunted mansion with a vampire lord")
	if prompt == "" {
		t.Fatal("empty prompt")
	}
	// Should contain the user's description
	if !containsSubstring(prompt, "haunted mansion") {
		t.Error("prompt should contain user description")
	}
}

func containsSubstring(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsStr(s, sub))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
```

- [ ] **Step 2: Run the test to verify it fails**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -run TestBuildPlannerPrompt -v`
Expected: FAIL — `buildPlannerPrompt` not defined.

- [ ] **Step 3: Implement the planner**

Create `services/game-api/internal/services/adventuregen/planner.go`:

```go
package adventuregen

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

func planAdventure(ctx context.Context, router llm.ModelRouter, userPrompt string) (*PlannerOutput, error) {
	resp, err := router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseAdventurePlanner,
		System:      plannerSystemPrompt,
		Prompt:      buildPlannerPrompt(userPrompt),
		MaxTokens:   8192,
		Temperature: 0.8,
		RequiredCaps: []llm.ModelCapability{llm.CapJSON, llm.CapCreative},
	})
	if err != nil {
		return nil, fmt.Errorf("planner LLM call: %w", err)
	}

	cleaned := llm.CleanJSON(resp.Text)
	var out PlannerOutput
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("parse planner output: %w (raw: %.200s)", err, cleaned)
	}

	if len(out.Scenes) == 0 {
		return nil, fmt.Errorf("planner produced no scenes")
	}
	if len(out.Batches) == 0 {
		out.Batches = defaultBatches(out.Scenes)
	}

	return &out, nil
}

func defaultBatches(scenes []SceneBrief) []SceneBatch {
	var simpleSlugs []string
	var batches []SceneBatch
	for _, s := range scenes {
		if s.Complexity == "elaborate" {
			batches = append(batches, SceneBatch{SceneSlugs: []string{s.Slug}, UseElaborate: true})
		} else {
			simpleSlugs = append(simpleSlugs, s.Slug)
		}
	}
	if len(simpleSlugs) > 0 {
		batches = append([]SceneBatch{{SceneSlugs: simpleSlugs, UseElaborate: false}}, batches...)
	}
	return batches
}

func buildPlannerPrompt(userDescription string) string {
	return fmt.Sprintf(`Design a tabletop RPG adventure module based on this description:

---
%s
---

Produce a JSON object with this exact structure:
{
  "slug": "kebab-case-slug",
  "campaign": {
    "title": "Adventure Title",
    "genre": "fantasy|sci_fi|superhero|horror|custom",
    "ruleset": "mvp_fantasy",
    "strictness": "cinematic|balanced|strict",
    "tone": {"grit": 1-10, "humor": 1-10, "lethality": 1-10, "heroism": 1-10},
    "tableConfig": {"violence": "standard", "puzzleDiff": "medium", "failureStyle": "consequential", "npcVerbosity": "natural"}
  },
  "characters": [
    {"slug": "name_slug", "name": "Full Name", "ancestry": "Human/Elf/Dwarf/etc", "className": "Fighter/Rogue/etc", "level": 1-5, "role": "brief role description", "startingScene": "scene_slug"}
  ],
  "scenes": [
    {"slug": "scene_slug", "title": "Scene Title", "summary": "2-3 sentence description", "complexity": "simple|elaborate", "zoneCount": 2-6, "entityCount": 0-8, "connections": ["other_scene_slug"]}
  ],
  "batches": [
    {"sceneSlugs": ["slug1", "slug2"], "useElaborate": false}
  ]
}

Guidelines:
- Create 3-7 scenes depending on scope. Use "elaborate" complexity for scenes with complex encounters, puzzles, or many NPCs. Use "simple" for transitional or straightforward scenes.
- Group simple connected scenes into one batch. Give elaborate scenes their own batch.
- Create 1-2 starter characters appropriate to the adventure.
- Scene connections must be bidirectional (if A connects to B, B connects to A).
- Every character's startingScene must reference an existing scene slug.
- Respond with ONLY the JSON object, no markdown fences.`, userDescription)
}

const plannerSystemPrompt = `You are an expert tabletop RPG adventure designer. You create rich, interconnected adventure modules with compelling NPCs, interesting locations, tactical combat encounters, and meaningful player choices. Your adventures balance exploration, social interaction, and combat. You understand pacing — not every scene needs a fight, and quiet moments make the action hit harder.

Always respond with valid JSON matching the requested schema exactly. Do not include any text outside the JSON object.`
```

- [ ] **Step 4: Run the tests to verify they pass**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -v`
Expected: PASS for both `TestParsePlannerOutput` and `TestBuildPlannerPrompt`.

- [ ] **Step 5: Commit**

```bash
git add services/game-api/internal/services/adventuregen/planner.go services/game-api/internal/services/adventuregen/planner_test.go
git commit -m "feat: implement adventure planner with structured prompt and JSON parsing"
```

---

### Task 4: Implement the Scene Builder

**Files:**
- Create: `services/game-api/internal/services/adventuregen/builder.go`
- Test: `services/game-api/internal/services/adventuregen/builder_test.go`

- [ ] **Step 1: Write the builder test**

```go
package adventuregen

import (
	"encoding/json"
	"testing"
)

func TestParseBuilderOutput(t *testing.T) {
	raw := `{
		"scenes": [{
			"slug": "tavern",
			"title": "The Rusty Flagon",
			"summary": "A run-down tavern.",
			"sensory": {
				"sight": ["Dim candlelight", "Scratched wooden tables"],
				"sound": ["Muffled conversation", "Crackling fire"],
				"smell": ["Stale ale", "Woodsmoke"],
				"atmosphere": ["Weary", "Watchful"]
			},
			"exits": [{"direction": "East", "targetScene": "forest_path", "description": "Door to the street", "locked": false}],
			"clocks": [],
			"hiddenFacts": [{"slug": "bartender_spy", "content": "The bartender reports to the goblin king.", "revealCondition": "Insight DC 15", "revealed": false}],
			"visibleFacts": ["The tavern is nearly empty tonight"],
			"zones": [
				{"slug": "bar", "name": "At the Bar", "description": "Long wooden bar with stools.", "adjacentZones": ["tables"], "tags": ["cover"]},
				{"slug": "tables", "name": "Common Area", "description": "Scattered tables and chairs.", "adjacentZones": ["bar"], "tags": ["exposed"]}
			],
			"entities": [{
				"slug": "bartender",
				"name": "Old Mags",
				"kind": "npc",
				"description": "A weathered woman with knowing eyes.",
				"disposition": "neutral",
				"zone": "bar",
				"visible": true,
				"knownToPlayer": true,
				"dialogueStyle": "Gruff but fair. Short sentences.",
				"goals": ["Keep the peace", "Gather information"],
				"secrets": ["Reports to the goblin king"],
				"conditions": []
			}],
			"objects": []
		}]
	}`

	var out BuilderOutput
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("parse builder output: %v", err)
	}

	if len(out.Scenes) != 1 {
		t.Fatalf("scene count = %d, want 1", len(out.Scenes))
	}

	scene := out.Scenes[0]
	if scene.Slug != "tavern" {
		t.Errorf("slug = %q, want tavern", scene.Slug)
	}
	if len(scene.Zones) != 2 {
		t.Errorf("zone count = %d, want 2", len(scene.Zones))
	}
	if len(scene.Entities) != 1 {
		t.Errorf("entity count = %d, want 1", len(scene.Entities))
	}
	if scene.Entities[0].Name != "Old Mags" {
		t.Errorf("entity name = %q", scene.Entities[0].Name)
	}
	if len(scene.Sensory.Sight) != 2 {
		t.Errorf("sensory sight count = %d, want 2", len(scene.Sensory.Sight))
	}
}

func TestBuildScenePrompt(t *testing.T) {
	briefs := []SceneBrief{
		{Slug: "tavern", Title: "The Rusty Flagon", Summary: "A run-down tavern.", Complexity: "simple", ZoneCount: 2, EntityCount: 3, Connections: []string{"forest_path"}},
	}
	campaignTitle := "The Goblin Caves"
	genre := "fantasy"

	prompt := buildScenePrompt(briefs, campaignTitle, genre)
	if prompt == "" {
		t.Fatal("empty prompt")
	}
	if !containsStr(prompt, "tavern") {
		t.Error("should contain scene slug")
	}
	if !containsStr(prompt, "Goblin Caves") {
		t.Error("should contain campaign title")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -run TestBuildScenePrompt -v`
Expected: FAIL — `buildScenePrompt` not defined.

- [ ] **Step 3: Implement the builder**

Create `services/game-api/internal/services/adventuregen/builder.go`:

```go
package adventuregen

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

func buildScenes(ctx context.Context, router llm.ModelRouter, batch SceneBatch, briefs []SceneBrief, campaignTitle, genre string) (*BuilderOutput, error) {
	var sceneBriefs []SceneBrief
	slugSet := make(map[string]bool)
	for _, slug := range batch.SceneSlugs {
		slugSet[slug] = true
	}
	for _, b := range briefs {
		if slugSet[b.Slug] {
			sceneBriefs = append(sceneBriefs, b)
		}
	}

	useCase := llm.UseAdventureBuilder
	var caps []llm.ModelCapability
	caps = append(caps, llm.CapJSON, llm.CapCreative)

	resp, err := router.Complete(ctx, llm.ModelRequest{
		UseCase:      useCase,
		System:       builderSystemPrompt,
		Prompt:       buildScenePrompt(sceneBriefs, campaignTitle, genre),
		MaxTokens:    8192,
		Temperature:  0.7,
		RequiredCaps: caps,
	})
	if err != nil {
		return nil, fmt.Errorf("builder LLM call: %w", err)
	}

	cleaned := llm.CleanJSON(resp.Text)
	var out BuilderOutput
	if err := json.Unmarshal([]byte(cleaned), &out); err != nil {
		return nil, fmt.Errorf("parse builder output: %w (raw: %.300s)", err, cleaned)
	}

	return &out, nil
}

func buildScenePrompt(briefs []SceneBrief, campaignTitle, genre string) string {
	var sceneParts []string
	for _, b := range briefs {
		sceneParts = append(sceneParts, fmt.Sprintf(
			`- slug: %q, title: %q, summary: %q, complexity: %s, target zones: %d, target entities: %d, connections: [%s]`,
			b.Slug, b.Title, b.Summary, b.Complexity, b.ZoneCount, b.EntityCount, strings.Join(b.Connections, ", "),
		))
	}

	return fmt.Sprintf(`Campaign: %q (genre: %s)

Flesh out these scene(s) into full detail:

%s

For each scene, produce complete data including:
- sensory details (sight, sound, smell, atmosphere — 2-4 items each)
- tactical zones with adjacency and tags (cover, exposed, elevated, narrow, hazard, etc.)
- entities (NPCs, enemies, creatures) with descriptions, disposition, dialogue style, goals, secrets, combat stats for enemies (ac, attackBonus, damageFormula), HP, and tactics
- objects with interaction verbs, preconditions, and outcomes
- exits connecting to other scene slugs (use the connections list)
- hidden facts with reveal conditions (skill check DCs)
- visible facts (2-4 per scene)
- clocks if appropriate (tension timers, patrol patterns)

Respond with ONLY a JSON object:
{
  "scenes": [<full ModuleScene objects>],
  "characters": [<CharacterTemplate objects if this batch should refine character stats>]
}

Entity kinds: "npc", "enemy", "ally", "creature"
Dispositions: "friendly", "neutral", "hostile", "afraid", "suspicious", "unknown"
Zone tags: "cover", "exposed", "elevated", "narrow", "hazard", "water", "difficult_terrain", "chokepoint", "sacred"
Object tags: "locked", "trap", "hidden", "readable", "portable", "mechanical", "clue"

For enemies, always include:
- stats: {"ac": N, "attackBonus": N, "damageFormula": "XdY+Z"}
- hp: {"current": N, "max": N}
- tactics: {"priority": ["action1", "action2"], "morale": 1-10, "preferredRange": "melee|ranged", "behavior": "aggressive|defensive|tactical|cowardly"}

Respond with ONLY the JSON object, no markdown fences.`,
		campaignTitle, genre, strings.Join(sceneParts, "\n"))
}

const builderSystemPrompt = `You are an expert tabletop RPG scene designer. You create vivid, tactically interesting locations with memorable NPCs and meaningful interactive objects. Your scenes have clear spatial layout (zones with adjacency), sensory richness, and hidden depth for players to discover.

Combat encounters should be tactically interesting — use terrain, cover, elevation, and enemy tactics to create dynamic fights rather than simple slugfests.

Always respond with valid JSON matching the requested schema exactly. Do not include any text outside the JSON object.`
```

- [ ] **Step 4: Run tests**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -v`
Expected: All 4 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add services/game-api/internal/services/adventuregen/builder.go services/game-api/internal/services/adventuregen/builder_test.go
git commit -m "feat: implement scene builder with structured prompts for fleshing out scenes"
```

---

### Task 5: Implement the Assembler

**Files:**
- Create: `services/game-api/internal/services/adventuregen/assembler.go`
- Test: `services/game-api/internal/services/adventuregen/assembler_test.go`

- [ ] **Step 1: Write the assembler test**

```go
package adventuregen

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestAssembleModule(t *testing.T) {
	plan := &PlannerOutput{
		Slug: "test-adventure",
		Campaign: domain.ModuleCampaign{
			Title:      "Test Adventure",
			Genre:      "fantasy",
			Ruleset:    "mvp_fantasy",
			Strictness: "balanced",
			Tone:       domain.CampaignTone{Grit: 5, Humor: 5, Lethality: 5, Heroism: 5},
			TableConfig: domain.TableConfig{Violence: "standard", PuzzleDiff: "medium", FailureStyle: "consequential", NpcVerbosity: "natural"},
		},
		Characters: []CharacterBrief{
			{Slug: "hero", Name: "Test Hero", Ancestry: "Human", ClassName: "Fighter", Level: 3, StartingScene: "tavern"},
		},
		Scenes: []SceneBrief{
			{Slug: "tavern", Title: "Tavern", Summary: "A tavern.", Complexity: "simple", Connections: []string{"dungeon"}},
			{Slug: "dungeon", Title: "Dungeon", Summary: "A dungeon.", Complexity: "elaborate", Connections: []string{"tavern"}},
		},
	}

	builtScenes := []domain.ModuleScene{
		{
			Slug: "tavern", Title: "Tavern", Summary: "A tavern.",
			Sensory: domain.SensoryDescription{Sight: []string{"Dim light"}, Sound: []string{"Chatter"}, Smell: []string{"Ale"}, Atmosphere: []string{"Cozy"}},
			Zones: []domain.ModuleZone{{Slug: "bar", Name: "Bar", Description: "The bar.", AdjacentZones: []string{}, Tags: []string{}}},
			Exits: []domain.ModuleExit{{Direction: "East", TargetScene: "dungeon", Description: "Door to dungeon", Locked: false}},
		},
		{
			Slug: "dungeon", Title: "Dungeon", Summary: "A dungeon.",
			Sensory: domain.SensoryDescription{Sight: []string{"Darkness"}, Sound: []string{"Dripping"}, Smell: []string{"Mold"}, Atmosphere: []string{"Dread"}},
			Zones: []domain.ModuleZone{{Slug: "entry", Name: "Entry", Description: "The entry.", AdjacentZones: []string{}, Tags: []string{}}},
			Exits: []domain.ModuleExit{{Direction: "West", TargetScene: "tavern", Description: "Back to tavern", Locked: false}},
		},
	}

	mod := assembleModule(plan, builtScenes)

	if mod.Schema != "referee-loop-module-v1" {
		t.Errorf("schema = %q", mod.Schema)
	}
	if mod.Slug != "test-adventure" {
		t.Errorf("slug = %q", mod.Slug)
	}
	if len(mod.Scenes) != 2 {
		t.Errorf("scene count = %d, want 2", len(mod.Scenes))
	}
	if len(mod.CharacterTemplates) != 1 {
		t.Errorf("char count = %d, want 1", len(mod.CharacterTemplates))
	}
	if mod.CharacterTemplates[0].Name != "Test Hero" {
		t.Errorf("char name = %q", mod.CharacterTemplates[0].Name)
	}
	if mod.CharacterTemplates[0].StartingScene != "tavern" {
		t.Errorf("starting scene = %q", mod.CharacterTemplates[0].StartingScene)
	}
	// Verify exits reference valid scene slugs
	sceneSlugs := make(map[string]bool)
	for _, s := range mod.Scenes {
		sceneSlugs[s.Slug] = true
	}
	for _, s := range mod.Scenes {
		for _, ex := range s.Exits {
			if ex.TargetScene != "" && !sceneSlugs[ex.TargetScene] {
				t.Errorf("scene %q exit references unknown scene %q", s.Slug, ex.TargetScene)
			}
		}
	}
}

func TestAssembleCharacterDefaults(t *testing.T) {
	plan := &PlannerOutput{
		Slug: "test",
		Campaign: domain.ModuleCampaign{Title: "Test"},
		Characters: []CharacterBrief{
			{Slug: "warrior", Name: "Warrior", Ancestry: "Human", ClassName: "Fighter", Level: 3, StartingScene: "start"},
		},
		Scenes: []SceneBrief{{Slug: "start"}},
	}

	mod := assembleModule(plan, []domain.ModuleScene{{Slug: "start", Title: "Start"}})

	ch := mod.CharacterTemplates[0]
	if ch.HP.Max <= 0 {
		t.Error("character should have default HP")
	}
	if ch.ArmorClass <= 0 {
		t.Error("character should have default AC")
	}
	if ch.Attributes.Strength <= 0 {
		t.Error("character should have default attributes")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -run TestAssembleModule -v`
Expected: FAIL — `assembleModule` not defined.

- [ ] **Step 3: Implement the assembler**

Create `services/game-api/internal/services/adventuregen/assembler.go`:

```go
package adventuregen

import "github.com/tedmccormick/referee-loop/services/game-api/internal/domain"

func assembleModule(plan *PlannerOutput, builtScenes []domain.ModuleScene) *domain.Module {
	sceneMap := make(map[string]domain.ModuleScene)
	for _, s := range builtScenes {
		sceneMap[s.Slug] = s
	}

	var scenes []domain.ModuleScene
	for _, brief := range plan.Scenes {
		if s, ok := sceneMap[brief.Slug]; ok {
			scenes = append(scenes, s)
		}
	}

	sceneSlugs := make(map[string]bool)
	for _, s := range scenes {
		sceneSlugs[s.Slug] = true
	}

	// Prune exits that reference non-existent scenes
	for i, s := range scenes {
		var validExits []domain.ModuleExit
		for _, ex := range s.Exits {
			if ex.TargetScene == "" || sceneSlugs[ex.TargetScene] {
				validExits = append(validExits, ex)
			}
		}
		scenes[i].Exits = validExits
	}

	// Ensure nil slices become empty slices for clean JSON
	for i := range scenes {
		if scenes[i].Exits == nil {
			scenes[i].Exits = []domain.ModuleExit{}
		}
		if scenes[i].Clocks == nil {
			scenes[i].Clocks = []domain.ModuleClock{}
		}
		if scenes[i].HiddenFacts == nil {
			scenes[i].HiddenFacts = []domain.ModuleHiddenFact{}
		}
		if scenes[i].VisibleFacts == nil {
			scenes[i].VisibleFacts = []string{}
		}
		if scenes[i].Zones == nil {
			scenes[i].Zones = []domain.ModuleZone{}
		}
		if scenes[i].Entities == nil {
			scenes[i].Entities = []domain.ModuleEntity{}
		}
		if scenes[i].Objects == nil {
			scenes[i].Objects = []domain.ModuleObject{}
		}
		for j := range scenes[i].Entities {
			if scenes[i].Entities[j].Conditions == nil {
				scenes[i].Entities[j].Conditions = []domain.Condition{}
			}
		}
	}

	chars := buildCharacterTemplates(plan.Characters)

	return &domain.Module{
		Schema:             "referee-loop-module-v1",
		Slug:               plan.Slug,
		Campaign:           plan.Campaign,
		CharacterTemplates: chars,
		Scenes:             scenes,
	}
}

func buildCharacterTemplates(briefs []CharacterBrief) []domain.CharacterTemplate {
	templates := make([]domain.CharacterTemplate, 0, len(briefs))
	for _, b := range briefs {
		hp := classBaseHP(b.ClassName, b.Level)
		ac := classBaseAC(b.ClassName)
		attrs := classBaseAttributes(b.ClassName)

		templates = append(templates, domain.CharacterTemplate{
			Slug:          b.Slug,
			Name:          b.Name,
			Ancestry:      b.Ancestry,
			ClassName:     b.ClassName,
			Level:         b.Level,
			HP:            domain.HitPoints{Current: hp, Max: hp},
			ArmorClass:    ac,
			Attributes:    attrs,
			Skills:        classBaseSkills(b.ClassName),
			Equipment:     classBaseEquipment(b.ClassName),
			StartingScene: b.StartingScene,
			StartingZone:  "",
		})
	}
	return templates
}

func classBaseHP(class string, level int) int {
	baseHP := map[string]int{
		"Fighter": 12, "Barbarian": 14, "Paladin": 12,
		"Rogue": 10, "Ranger": 12, "Monk": 10,
		"Wizard": 8, "Sorcerer": 8, "Warlock": 10,
		"Cleric": 10, "Druid": 10, "Bard": 10,
	}
	base, ok := baseHP[class]
	if !ok {
		base = 10
	}
	return base + (level-1)*(base/2+1)
}

func classBaseAC(class string) int {
	ac := map[string]int{
		"Fighter": 16, "Barbarian": 14, "Paladin": 18,
		"Rogue": 14, "Ranger": 15, "Monk": 14,
		"Wizard": 12, "Sorcerer": 12, "Warlock": 13,
		"Cleric": 16, "Druid": 13, "Bard": 14,
	}
	if v, ok := ac[class]; ok {
		return v
	}
	return 12
}

func classBaseAttributes(class string) domain.Attributes {
	defaults := map[string]domain.Attributes{
		"Fighter":   {Strength: 16, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10},
		"Rogue":     {Strength: 10, Dexterity: 16, Constitution: 12, Intelligence: 14, Wisdom: 11, Charisma: 13},
		"Wizard":    {Strength: 8, Dexterity: 12, Constitution: 12, Intelligence: 16, Wisdom: 13, Charisma: 10},
		"Cleric":    {Strength: 14, Dexterity: 10, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 12},
		"Ranger":    {Strength: 12, Dexterity: 16, Constitution: 12, Intelligence: 12, Wisdom: 14, Charisma: 10},
		"Barbarian": {Strength: 16, Dexterity: 14, Constitution: 16, Intelligence: 8, Wisdom: 10, Charisma: 10},
		"Paladin":   {Strength: 16, Dexterity: 10, Constitution: 14, Intelligence: 10, Wisdom: 12, Charisma: 14},
		"Bard":      {Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 12, Wisdom: 10, Charisma: 16},
		"Warlock":   {Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 12, Wisdom: 10, Charisma: 16},
		"Sorcerer":  {Strength: 8, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 16},
		"Monk":      {Strength: 12, Dexterity: 16, Constitution: 12, Intelligence: 10, Wisdom: 14, Charisma: 10},
		"Druid":     {Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 12, Wisdom: 16, Charisma: 10},
	}
	if a, ok := defaults[class]; ok {
		return a
	}
	return domain.Attributes{Strength: 10, Dexterity: 10, Constitution: 10, Intelligence: 10, Wisdom: 10, Charisma: 10}
}

func classBaseSkills(class string) map[string]int {
	defaults := map[string]map[string]int{
		"Fighter":   {"athletics": 5, "intimidation": 2, "perception": 2},
		"Rogue":     {"stealth": 5, "perception": 3, "investigation": 4, "deception": 3, "sleight_of_hand": 3},
		"Wizard":    {"arcana": 5, "history": 3, "investigation": 3},
		"Cleric":    {"religion": 4, "medicine": 4, "insight": 3},
		"Ranger":    {"survival": 4, "perception": 4, "stealth": 3, "nature": 2},
		"Barbarian": {"athletics": 5, "intimidation": 3, "survival": 2},
		"Paladin":   {"athletics": 3, "persuasion": 4, "religion": 2},
		"Bard":      {"performance": 5, "persuasion": 4, "deception": 3, "insight": 2},
		"Warlock":   {"arcana": 3, "deception": 4, "intimidation": 3},
		"Sorcerer":  {"arcana": 4, "persuasion": 3, "insight": 2},
		"Monk":      {"acrobatics": 4, "stealth": 3, "insight": 3},
		"Druid":     {"nature": 5, "survival": 4, "perception": 3},
	}
	if s, ok := defaults[class]; ok {
		return s
	}
	return map[string]int{}
}

func classBaseEquipment(class string) []domain.EquipmentItem {
	defaults := map[string][]domain.EquipmentItem{
		"Fighter": {
			{Name: "Longsword", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Shield", Tags: []string{"armor", "shield"}, Equipped: true},
			{Name: "Chain mail", Tags: []string{"armor", "heavy"}, Equipped: true},
			{Name: "Healing potion", Tags: []string{"consumable", "healing"}, Equipped: false},
		},
		"Rogue": {
			{Name: "Short sword", Tags: []string{"weapon", "melee", "finesse"}, Equipped: true},
			{Name: "Dagger", Tags: []string{"weapon", "melee", "thrown", "finesse"}, Equipped: true},
			{Name: "Leather armor", Tags: []string{"armor", "light"}, Equipped: true},
			{Name: "Thieves' tools", Tags: []string{"tool", "lockpicking"}, Equipped: false},
		},
		"Wizard": {
			{Name: "Quarterstaff", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Spellbook", Tags: []string{"arcane_focus"}, Equipped: true},
			{Name: "Robes", Tags: []string{"armor", "cloth"}, Equipped: true},
		},
		"Cleric": {
			{Name: "Mace", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Shield", Tags: []string{"armor", "shield"}, Equipped: true},
			{Name: "Scale mail", Tags: []string{"armor", "medium"}, Equipped: true},
			{Name: "Holy symbol", Tags: []string{"divine_focus"}, Equipped: true},
		},
	}
	if e, ok := defaults[class]; ok {
		return e
	}
	return []domain.EquipmentItem{
		{Name: "Short sword", Tags: []string{"weapon", "melee"}, Equipped: true},
		{Name: "Leather armor", Tags: []string{"armor", "light"}, Equipped: true},
	}
}
```

- [ ] **Step 4: Run tests**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -v`
Expected: All tests PASS including `TestAssembleModule` and `TestAssembleCharacterDefaults`.

- [ ] **Step 5: Commit**

```bash
git add services/game-api/internal/services/adventuregen/assembler.go services/game-api/internal/services/adventuregen/assembler_test.go
git commit -m "feat: implement module assembler with character defaults and slug validation"
```

---

### Task 6: Implement the Pipeline Orchestrator

**Files:**
- Create: `services/game-api/internal/services/adventuregen/pipeline.go`
- Test: `services/game-api/internal/services/adventuregen/pipeline_test.go`

- [ ] **Step 1: Write the pipeline test**

```go
package adventuregen

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

type mockRouter struct {
	callCount int
	responses []string
}

func (m *mockRouter) Complete(ctx context.Context, req llm.ModelRequest) (*llm.ModelResponse, error) {
	idx := m.callCount
	m.callCount++
	if idx >= len(m.responses) {
		idx = len(m.responses) - 1
	}
	return &llm.ModelResponse{
		Text:    m.responses[idx],
		Model:   "test-model",
		Provider: "test",
	}, nil
}

func TestPipelineRun(t *testing.T) {
	plannerResp := PlannerOutput{
		Slug: "test-adventure",
		Campaign: domain.ModuleCampaign{
			Title: "Test", Genre: "fantasy", Ruleset: "mvp_fantasy", Strictness: "balanced",
			Tone: domain.CampaignTone{Grit: 5, Humor: 5, Lethality: 5, Heroism: 5},
			TableConfig: domain.TableConfig{Violence: "standard", PuzzleDiff: "medium", FailureStyle: "consequential", NpcVerbosity: "natural"},
		},
		Characters: []CharacterBrief{
			{Slug: "hero", Name: "Hero", Ancestry: "Human", ClassName: "Fighter", Level: 1, StartingScene: "room"},
		},
		Scenes: []SceneBrief{
			{Slug: "room", Title: "Room", Summary: "A room.", Complexity: "simple", ZoneCount: 1, EntityCount: 0, Connections: []string{}},
		},
		Batches: []SceneBatch{
			{SceneSlugs: []string{"room"}, UseElaborate: false},
		},
	}
	plannerJSON, _ := json.Marshal(plannerResp)

	builderResp := BuilderOutput{
		Scenes: []domain.ModuleScene{
			{
				Slug: "room", Title: "Room", Summary: "A room.",
				Sensory: domain.SensoryDescription{Sight: []string{"Walls"}, Sound: []string{"Silence"}, Smell: []string{"Dust"}, Atmosphere: []string{"Empty"}},
				Zones: []domain.ModuleZone{{Slug: "center", Name: "Center", Description: "Center of room.", AdjacentZones: []string{}, Tags: []string{}}},
				Exits: []domain.ModuleExit{}, Clocks: []domain.ModuleClock{}, HiddenFacts: []domain.ModuleHiddenFact{},
				VisibleFacts: []string{"It's a room"}, Entities: []domain.ModuleEntity{}, Objects: []domain.ModuleObject{},
			},
		},
	}
	builderJSON, _ := json.Marshal(builderResp)

	router := &mockRouter{
		responses: []string{string(plannerJSON), string(builderJSON)},
	}

	var events []ProgressEvent
	onProgress := func(e ProgressEvent) {
		events = append(events, e)
	}

	p := NewPipeline(router)
	mod, err := p.Run(context.Background(), "A simple room", onProgress)
	if err != nil {
		t.Fatalf("pipeline error: %v", err)
	}

	if mod.Slug != "test-adventure" {
		t.Errorf("slug = %q", mod.Slug)
	}
	if len(mod.Scenes) != 1 {
		t.Errorf("scene count = %d", len(mod.Scenes))
	}
	if len(mod.CharacterTemplates) != 1 {
		t.Errorf("char count = %d", len(mod.CharacterTemplates))
	}
	if router.callCount != 2 {
		t.Errorf("LLM calls = %d, want 2 (planner + 1 builder batch)", router.callCount)
	}

	// Verify progress events were sent
	hasPlanning := false
	hasBuilding := false
	hasDone := false
	for _, e := range events {
		switch e.Stage {
		case "planning":
			hasPlanning = true
		case "building":
			hasBuilding = true
		case "done":
			hasDone = true
		}
	}
	if !hasPlanning || !hasBuilding || !hasDone {
		t.Errorf("missing progress events: planning=%v building=%v done=%v", hasPlanning, hasBuilding, hasDone)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -run TestPipelineRun -v`
Expected: FAIL — `NewPipeline` not defined.

- [ ] **Step 3: Implement the pipeline**

Create `services/game-api/internal/services/adventuregen/pipeline.go`:

```go
package adventuregen

import (
	"context"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

type Pipeline struct {
	router llm.ModelRouter
}

func NewPipeline(router llm.ModelRouter) *Pipeline {
	return &Pipeline{router: router}
}

func (p *Pipeline) Run(ctx context.Context, userPrompt string, onProgress func(ProgressEvent)) (*domain.Module, error) {
	if onProgress == nil {
		onProgress = func(ProgressEvent) {}
	}

	// Stage 1: Plan
	onProgress(ProgressEvent{Stage: "planning", Message: "Designing your adventure...", Progress: 5})

	plan, err := planAdventure(ctx, p.router, userPrompt)
	if err != nil {
		onProgress(ProgressEvent{Stage: "error", Message: fmt.Sprintf("Planning failed: %v", err)})
		return nil, fmt.Errorf("planning: %w", err)
	}

	onProgress(ProgressEvent{
		Stage:   "planning",
		Message: fmt.Sprintf("Planned %d scenes in %d batches", len(plan.Scenes), len(plan.Batches)),
		Progress: 20,
	})

	// Stage 2: Build scenes
	totalBatches := len(plan.Batches)
	var allScenes []domain.ModuleScene

	for i, batch := range plan.Batches {
		onProgress(ProgressEvent{
			Stage:      "building",
			Message:    fmt.Sprintf("Building scenes: %v", batch.SceneSlugs),
			Progress:   20 + (70 * (i) / totalBatches),
			BatchIdx:   i + 1,
			BatchTotal: totalBatches,
		})

		result, err := buildScenes(ctx, p.router, batch, plan.Scenes, plan.Campaign.Title, string(plan.Campaign.Genre))
		if err != nil {
			onProgress(ProgressEvent{Stage: "error", Message: fmt.Sprintf("Building batch %d failed: %v", i+1, err)})
			return nil, fmt.Errorf("building batch %d (%v): %w", i+1, batch.SceneSlugs, err)
		}

		allScenes = append(allScenes, result.Scenes...)
	}

	// Stage 3: Assemble
	onProgress(ProgressEvent{Stage: "assembling", Message: "Assembling module...", Progress: 90})

	mod := assembleModule(plan, allScenes)

	onProgress(ProgressEvent{
		Stage:    "done",
		Message:  fmt.Sprintf("Generated %q with %d scenes and %d characters", mod.Campaign.Title, len(mod.Scenes), len(mod.CharacterTemplates)),
		Progress: 100,
	})

	return mod, nil
}
```

- [ ] **Step 4: Run tests**

Run: `cd services/game-api && go test ./internal/services/adventuregen/ -v`
Expected: All tests PASS.

- [ ] **Step 5: Commit**

```bash
git add services/game-api/internal/services/adventuregen/pipeline.go services/game-api/internal/services/adventuregen/pipeline_test.go
git commit -m "feat: implement adventure generation pipeline orchestrator with progress events"
```

---

### Task 7: Add API Handler with SSE Streaming

**Files:**
- Create: `services/game-api/internal/api/handlers/adventuregen.go`
- Modify: `services/game-api/internal/api/routes.go`

- [ ] **Step 1: Implement the SSE handler**

Create `services/game-api/internal/api/handlers/adventuregen.go`:

```go
package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/adventuregen"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

type AdventureGenHandler struct {
	router llm.ModelRouter
}

func NewAdventureGenHandler(router llm.ModelRouter) *AdventureGenHandler {
	return &AdventureGenHandler{router: router}
}

type generateRequest struct {
	Prompt string `json:"prompt" binding:"required"`
}

func (h *AdventureGenHandler) Generate(c *gin.Context) {
	var req generateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.router == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "no LLM provider configured"})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
		return
	}

	sendSSE := func(event string, data any) {
		jsonData, _ := json.Marshal(data)
		fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, jsonData)
		flusher.Flush()
	}

	pipeline := adventuregen.NewPipeline(h.router)

	onProgress := func(e adventuregen.ProgressEvent) {
		sendSSE("progress", e)
	}

	mod, err := pipeline.Run(c.Request.Context(), req.Prompt, onProgress)
	if err != nil {
		log.Printf("adventure gen error: %v", err)
		sendSSE("error", gin.H{"error": err.Error()})
		return
	}

	sendSSE("complete", mod)
}
```

- [ ] **Step 2: Wire up routes**

In `services/game-api/internal/api/routes.go`, after the existing handler declarations (around line 213), add:

```go
var adventureGenH *handlers.AdventureGenHandler
if router != nil {
	adventureGenH = handlers.NewAdventureGenHandler(router)
}
```

Inside the `api` route group (around line 241, after the usage routes), add:

```go
if adventureGenH != nil {
	api.POST("/adventures/generate", optionalAuth, adventureGenH.Generate)
}
```

- [ ] **Step 3: Build to verify**

Run: `cd services/game-api && go build ./...`
Expected: clean build.

- [ ] **Step 4: Commit**

```bash
git add services/game-api/internal/api/handlers/adventuregen.go services/game-api/internal/api/routes.go
git commit -m "feat: add SSE endpoint for adventure generation pipeline"
```

---

### Task 8: Frontend SSE Client

**Files:**
- Create: `apps/web/src/lib/adventureGenApi.ts`

- [ ] **Step 1: Implement the SSE client**

```typescript
import { getAuthToken } from "./api";

export interface ProgressEvent {
  stage: "planning" | "building" | "assembling" | "done" | "error";
  message: string;
  progress: number;
  batchIdx?: number;
  batchTotal?: number;
}

export interface GenerateCallbacks {
  onProgress: (event: ProgressEvent) => void;
  onComplete: (module: unknown) => void;
  onError: (error: string) => void;
}

export function generateAdventure(
  prompt: string,
  callbacks: GenerateCallbacks
): AbortController {
  const controller = new AbortController();
  const token = getAuthToken();

  fetch("/api/adventures/generate", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({ prompt }),
    signal: controller.signal,
  })
    .then(async (response) => {
      if (!response.ok) {
        const err = await response.json().catch(() => ({ error: response.statusText }));
        callbacks.onError(err.error || "Generation failed");
        return;
      }

      const reader = response.body?.getReader();
      if (!reader) {
        callbacks.onError("Streaming not supported");
        return;
      }

      const decoder = new TextDecoder();
      let buffer = "";

      while (true) {
        const { done, value } = await reader.read();
        if (done) break;

        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split("\n");
        buffer = lines.pop() || "";

        let eventType = "";
        for (const line of lines) {
          if (line.startsWith("event: ")) {
            eventType = line.slice(7).trim();
          } else if (line.startsWith("data: ") && eventType) {
            try {
              const data = JSON.parse(line.slice(6));
              switch (eventType) {
                case "progress":
                  callbacks.onProgress(data as ProgressEvent);
                  break;
                case "complete":
                  callbacks.onComplete(data);
                  break;
                case "error":
                  callbacks.onError(data.error || "Unknown error");
                  break;
              }
            } catch {
              // skip malformed JSON
            }
            eventType = "";
          } else if (line === "") {
            eventType = "";
          }
        }
      }
    })
    .catch((err) => {
      if (err.name !== "AbortError") {
        callbacks.onError(err.message || "Network error");
      }
    });

  return controller;
}
```

- [ ] **Step 2: Commit**

```bash
git add apps/web/src/lib/adventureGenApi.ts
git commit -m "feat: add SSE client for adventure generation streaming"
```

---

### Task 9: Export AdventureBuilder Form Types and Accept Initial Module

**Files:**
- Modify: `apps/web/src/components/AdventureBuilder.tsx`

This task makes two changes to the existing `AdventureBuilder`:
1. Export the form type interfaces so `AdventureWizard` can construct initial state
2. Accept an optional `initialModule` prop to pre-populate from AI generation

- [ ] **Step 1: Export the form types**

At the top of `AdventureBuilder.tsx`, change all the `interface` declarations from file-private to exported. Prefix each with `export`:

Change these (around lines 58-90):
```typescript
export interface SensoryForm { sight: string[]; sound: string[]; smell: string[]; atmosphere: string[] }
export interface ExitForm { direction: string; targetScene: string; description: string; locked: boolean }
export interface ClockForm { slug: string; name: string; current: number; max: number; visible: boolean; triggerDescription: string }
export interface HiddenFactForm { slug: string; content: string; revealCondition: string; revealed: boolean }
export interface ZoneForm { slug: string; name: string; description: string; adjacentZones: string[]; tags: string[] }
export interface EntityForm {
  slug: string; name: string; kind: string; description: string; disposition: string;
  zone: string; visible: boolean; knownToPlayer: boolean; dialogueStyle: string;
  goals: string[]; secrets: string[]; conditions: { name: string; source: string; duration: number }[];
  hp: { current: number; max: number } | null;
  stats: { ac: number; attackBonus: number; damageFormula: string } | null;
  tactics: { priority: string[]; morale: number; preferredRange: string; behavior: string } | null;
}
export interface ObjForm { slug: string; name: string; description: string; zone: string; tags: string[]; state: Record<string, unknown>; interactions: { verb: string; precondition: string; outcome: string }[] }
export interface CharTemplateForm {
  slug: string; name: string; ancestry: string; className: string; level: number;
  hp: { current: number; max: number }; armorClass: number;
  attributes: { strength: number; dexterity: number; constitution: number; intelligence: number; wisdom: number; charisma: number };
  skills: Record<string, number>; equipment: { name: string; tags: string[]; equipped: boolean }[];
  startingScene: string; startingZone: string;
}
export interface SceneForm {
  slug: string; title: string; summary: string; sensory: SensoryForm;
  exits: ExitForm[]; clocks: ClockForm[]; hiddenFacts: HiddenFactForm[];
  visibleFacts: string[]; zones: ZoneForm[]; entities: EntityForm[]; objects: ObjForm[];
}
```

- [ ] **Step 2: Add initialModule prop**

Change the `Props` interface to:

```typescript
interface Props {
  onCreated: () => void;
  onCancel: () => void;
  initialModule?: unknown;
}
```

Change the component signature:

```typescript
export function AdventureBuilder({ onCreated, onCancel, initialModule }: Props) {
```

- [ ] **Step 3: Add module-to-form conversion and useEffect**

Add this function before the component (after the blank factory helpers, around line 55):

```typescript
function moduleToFormState(mod: any): {
  title: string; genre: string; ruleset: string; strictness: string;
  tone: { grit: number; humor: number; lethality: number; heroism: number };
  scenes: SceneForm[]; chars: CharTemplateForm[];
} | null {
  if (!mod?.campaign?.title) return null;
  try {
    const campaign = mod.campaign;
    const scenes: SceneForm[] = (mod.scenes || []).map((s: any, i: number) => ({
      slug: s.slug || `scene_${i + 1}`,
      title: s.title || "",
      summary: s.summary || "",
      sensory: {
        sight: s.sensory?.sight?.length ? s.sensory.sight : [""],
        sound: s.sensory?.sound?.length ? s.sensory.sound : [""],
        smell: s.sensory?.smell?.length ? s.sensory.smell : [""],
        atmosphere: s.sensory?.atmosphere?.length ? s.sensory.atmosphere : [""],
      },
      exits: (s.exits || []).map((e: any) => ({ direction: e.direction || "", targetScene: e.targetScene || "", description: e.description || "", locked: !!e.locked })),
      clocks: (s.clocks || []).map((c: any) => ({ slug: c.slug || "", name: c.name || "", current: c.current || 0, max: c.max || 6, visible: !!c.visible, triggerDescription: c.triggerDescription || "" })),
      hiddenFacts: (s.hiddenFacts || []).map((h: any) => ({ slug: h.slug || "", content: h.content || "", revealCondition: h.revealCondition || "", revealed: false })),
      visibleFacts: s.visibleFacts?.length ? s.visibleFacts : [""],
      zones: (s.zones || []).map((z: any) => ({ slug: z.slug || "", name: z.name || "", description: z.description || "", adjacentZones: z.adjacentZones || [], tags: z.tags || [] })),
      entities: (s.entities || []).map((e: any) => ({
        slug: e.slug || "", name: e.name || "", kind: e.kind || "npc", description: e.description || "",
        disposition: e.disposition || "neutral", zone: e.zone || "", visible: e.visible !== false, knownToPlayer: e.knownToPlayer !== false,
        dialogueStyle: e.dialogueStyle || "", goals: e.goals?.length ? e.goals : [""], secrets: e.secrets?.length ? e.secrets : [],
        conditions: (e.conditions || []).map((c: any) => ({ name: c.name || "", source: c.source || "", duration: c.duration || 0 })),
        hp: e.hp ? { current: e.hp.current, max: e.hp.max } : null,
        stats: e.stats ? { ac: e.stats.ac, attackBonus: e.stats.attackBonus, damageFormula: e.stats.damageFormula } : null,
        tactics: e.tactics ? { priority: e.tactics.priority || [], morale: e.tactics.morale || 5, preferredRange: e.tactics.preferredRange || "melee", behavior: e.tactics.behavior || "defensive" } : null,
      })),
      objects: (s.objects || []).map((o: any) => ({
        slug: o.slug || "", name: o.name || "", description: o.description || "", zone: o.zone || "",
        tags: o.tags || [], state: o.state || {},
        interactions: (o.interactions || []).map((i: any) => ({ verb: i.verb || "", precondition: i.precondition || "", outcome: i.outcome || "" })),
      })),
    }));

    const chars: CharTemplateForm[] = (mod.characterTemplates || []).map((c: any) => ({
      slug: c.slug || "", name: c.name || "", ancestry: c.ancestry || "Human", className: c.className || "Fighter",
      level: c.level || 1, hp: c.hp || { current: 10, max: 10 }, armorClass: c.armorClass || 10,
      attributes: c.attributes || { strength: 10, dexterity: 10, constitution: 10, intelligence: 10, wisdom: 10, charisma: 10 },
      skills: c.skills || {}, equipment: (c.equipment || []).map((e: any) => ({ name: e.name, tags: e.tags || [], equipped: !!e.equipped })),
      startingScene: c.startingScene || "", startingZone: c.startingZone || "",
    }));

    return {
      title: campaign.title, genre: campaign.genre || "fantasy",
      ruleset: campaign.ruleset || "mvp_fantasy", strictness: campaign.strictness || "balanced",
      tone: campaign.tone || { grit: 5, humor: 5, lethality: 5, heroism: 5 },
      scenes: scenes.length ? scenes : [blankScene(0)],
      chars: chars.length ? chars : [blankCharTemplate()],
    };
  } catch {
    return null;
  }
}
```

- [ ] **Step 4: Wire initial state into useState calls**

Replace the initial useState declarations inside the component (lines ~103-118) with:

```typescript
const initial = initialModule ? moduleToFormState(initialModule) : null;
const [title, setTitle] = useState(initial?.title ?? "");
const [genre, setGenre] = useState(initial?.genre ?? "fantasy");
const [ruleset, setRuleset] = useState(initial?.ruleset ?? "mvp_fantasy");
const [strictness, setStrictness] = useState(initial?.strictness ?? "balanced");
const [tone, setTone] = useState(initial?.tone ?? { grit: 5, humor: 5, lethality: 5, heroism: 5 });
const [scenes, setScenes] = useState<SceneForm[]>(initial?.scenes ?? [blankScene(0)]);
const [chars, setChars] = useState<CharTemplateForm[]>(initial?.chars ?? [blankCharTemplate()]);
```

- [ ] **Step 5: Build to verify**

Run: `cd apps/web && npx tsc --noEmit`
Expected: no errors.

- [ ] **Step 6: Commit**

```bash
git add apps/web/src/components/AdventureBuilder.tsx
git commit -m "feat: export form types and accept initialModule prop for AI pre-fill"
```

---

### Task 10: Implement the Adventure Wizard Component

**Files:**
- Create: `apps/web/src/components/AdventureWizard.tsx`

- [ ] **Step 1: Create the three-step wizard**

```typescript
import { useState, useRef } from "react";
import { generateAdventure, type ProgressEvent } from "../lib/adventureGenApi";
import { AdventureBuilder } from "./AdventureBuilder";

interface Props {
  onCreated: () => void;
  onCancel: () => void;
}

type Step = "prompt" | "generating" | "editor";

export function AdventureWizard({ onCreated, onCancel }: Props) {
  const [step, setStep] = useState<Step>("prompt");
  const [prompt, setPrompt] = useState("");
  const [progress, setProgress] = useState<ProgressEvent | null>(null);
  const [progressLog, setProgressLog] = useState<string[]>([]);
  const [generatedModule, setGeneratedModule] = useState<unknown>(null);
  const [error, setError] = useState<string | null>(null);
  const controllerRef = useRef<AbortController | null>(null);

  function handleGenerate() {
    if (!prompt.trim()) return;
    setStep("generating");
    setError(null);
    setProgressLog([]);

    controllerRef.current = generateAdventure(prompt, {
      onProgress: (event) => {
        setProgress(event);
        setProgressLog((prev) => [...prev, event.message]);
      },
      onComplete: (module) => {
        setGeneratedModule(module);
        setStep("editor");
      },
      onError: (err) => {
        setError(err);
        setStep("prompt");
      },
    });
  }

  function handleCancel() {
    if (controllerRef.current) {
      controllerRef.current.abort();
    }
    onCancel();
  }

  if (step === "editor" && generatedModule) {
    return (
      <AdventureBuilder
        onCreated={onCreated}
        onCancel={() => {
          setGeneratedModule(null);
          setStep("prompt");
        }}
        initialModule={generatedModule}
      />
    );
  }

  return (
    <div className="h-screen flex flex-col items-center justify-center gap-6 p-8">
      <div className="text-center">
        <h1 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2">
          Create Adventure with AI
        </h1>
        <p className="text-sm text-[var(--color-text-muted)] max-w-lg">
          Describe the adventure you want to create. Be as specific or vague as you like —
          include setting, tone, key characters, plot hooks, or just a one-line concept.
        </p>
      </div>

      {error && (
        <p className="text-sm text-[var(--color-accent)] max-w-md text-center">{error}</p>
      )}

      {step === "prompt" && (
        <div className="w-full max-w-lg flex flex-col gap-4">
          <textarea
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            rows={6}
            placeholder={`Example: "A dark fantasy adventure set in a haunted mansion. The players are hired to investigate disappearances. There's a vampire lord in the basement, but the real villain is the seemingly helpful butler. Include a ballroom encounter, a library with puzzle clues, and a climactic battle in the wine cellar catacombs."`}
            className="w-full px-4 py-3 rounded-lg border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm resize-none focus:outline-none focus:border-[var(--color-accent)]"
            autoFocus
          />
          <div className="flex justify-between">
            <button
              onClick={onCancel}
              className="text-sm px-4 py-2 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
            >
              Cancel
            </button>
            <button
              onClick={handleGenerate}
              disabled={!prompt.trim()}
              className="text-sm px-6 py-2 rounded bg-[var(--color-accent)] text-[var(--color-bg-main)] font-medium hover:opacity-90 disabled:opacity-50"
            >
              Generate Adventure
            </button>
          </div>
        </div>
      )}

      {step === "generating" && (
        <div className="w-full max-w-lg flex flex-col gap-4 items-center">
          {/* Progress bar */}
          <div className="w-full bg-[var(--color-bg-surface)] rounded-full h-2 overflow-hidden">
            <div
              className="h-full bg-[var(--color-accent)] transition-all duration-500"
              style={{ width: `${progress?.progress ?? 0}%` }}
            />
          </div>
          <p className="text-sm text-[var(--color-text-primary)] font-medium">
            {progress?.message ?? "Starting..."}
          </p>
          {progress?.batchTotal && progress.batchTotal > 1 && (
            <p className="text-xs text-[var(--color-text-muted)]">
              Batch {progress.batchIdx} of {progress.batchTotal}
            </p>
          )}

          {/* Progress log */}
          <div className="w-full max-h-32 overflow-y-auto bg-[var(--color-bg-panel)] rounded border border-[var(--color-border)] p-3">
            {progressLog.map((msg, i) => (
              <p key={i} className="text-xs text-[var(--color-text-muted)]">
                {msg}
              </p>
            ))}
          </div>

          <button
            onClick={handleCancel}
            className="text-sm px-4 py-2 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
          >
            Cancel
          </button>
        </div>
      )}
    </div>
  );
}
```

- [ ] **Step 2: Build to verify**

Run: `cd apps/web && npx tsc --noEmit`
Expected: no errors.

- [ ] **Step 3: Commit**

```bash
git add apps/web/src/components/AdventureWizard.tsx
git commit -m "feat: add AdventureWizard with AI prompt, progress streaming, and editor handoff"
```

---

### Task 11: Wire AdventureWizard into CampaignSelect

**Files:**
- Modify: `apps/web/src/components/CampaignSelect.tsx`

- [ ] **Step 1: Replace AdventureBuilder import with AdventureWizard**

In `CampaignSelect.tsx`, change the import on line 6:

```typescript
import { AdventureWizard } from "./AdventureWizard";
```

Remove the `AdventureBuilder` import (line 6 in original).

- [ ] **Step 2: Update the adventure-builder view rendering**

Replace the `if (view.kind === "adventure-builder")` block (lines 98-105) with:

```typescript
if (view.kind === "adventure-builder") {
  return (
    <AdventureWizard
      onCreated={handleAdventureCreated}
      onCancel={() => setView({ kind: "list" })}
    />
  );
}
```

- [ ] **Step 3: Build to verify**

Run: `cd apps/web && npx tsc --noEmit`
Expected: no errors.

- [ ] **Step 4: Commit**

```bash
git add apps/web/src/components/CampaignSelect.tsx
git commit -m "feat: wire AdventureWizard into campaign select flow"
```

---

### Task 12: Full Stack Build Verification

**Files:** None (verification only)

- [ ] **Step 1: Backend build**

Run: `cd services/game-api && go build ./...`
Expected: clean build.

- [ ] **Step 2: Backend tests**

Run: `cd services/game-api && go test ./...`
Expected: all tests pass.

- [ ] **Step 3: Frontend type check**

Run: `cd apps/web && npx tsc --noEmit`
Expected: no errors.

- [ ] **Step 4: Run the frontend dev server and verify the UI**

Run: `cd apps/web && npm run dev`

1. Navigate to `http://localhost:5173`
2. Log in or continue as guest
3. Click "Create New Adventure"
4. Verify the AI prompt screen appears with textarea and Generate button
5. Verify Cancel returns to campaign list

- [ ] **Step 5: Final commit (if any fixups needed)**

```bash
git add -A
git commit -m "fix: post-integration cleanup for adventure generator"
```

---

## Summary

| Task | Description | Key Files |
|------|-------------|-----------|
| 1 | LLM use case constants + model routing | `router.go`, `logging_router.go`, `models.yaml` |
| 2 | Planner output types | `adventuregen/types.go` |
| 3 | Planner implementation | `adventuregen/planner.go` |
| 4 | Scene Builder implementation | `adventuregen/builder.go` |
| 5 | Assembler implementation | `adventuregen/assembler.go` |
| 6 | Pipeline orchestrator | `adventuregen/pipeline.go` |
| 7 | API handler with SSE | `handlers/adventuregen.go`, `routes.go` |
| 8 | Frontend SSE client | `adventureGenApi.ts` |
| 9 | AdventureBuilder accepts initial module | `AdventureBuilder.tsx` |
| 10 | AdventureWizard component | `AdventureWizard.tsx` |
| 11 | Wire wizard into CampaignSelect | `CampaignSelect.tsx` |
| 12 | Full stack verification | (build + test) |
