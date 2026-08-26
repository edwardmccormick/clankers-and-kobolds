package adventuregen

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

func planAdventure(ctx context.Context, router llm.ModelRouter, userPrompt string) (*PlannerOutput, error) {
	resp, err := router.Complete(ctx, llm.ModelRequest{
		UseCase:      llm.UseAdventurePlanner,
		System:       plannerSystemPrompt,
		Prompt:       buildPlannerPrompt(userPrompt),
		JSONSchema:   true,
		MaxTokens:    12288,
		Temperature:  0.8,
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
