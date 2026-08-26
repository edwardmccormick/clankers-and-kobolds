package adventuregen

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

func buildScenes(ctx context.Context, router llm.ModelRouter, batch SceneBatch, briefs []SceneBrief, campaignTitle, genre string) (*BuilderOutput, error) {
	slugSet := make(map[string]bool)
	for _, slug := range batch.SceneSlugs {
		slugSet[slug] = true
	}
	var sceneBriefs []SceneBrief
	for _, b := range briefs {
		if slugSet[b.Slug] {
			sceneBriefs = append(sceneBriefs, b)
		}
	}

	resp, err := router.Complete(ctx, llm.ModelRequest{
		UseCase:      llm.UseAdventureBuilder,
		System:       builderSystemPrompt,
		Prompt:       buildScenePrompt(sceneBriefs, campaignTitle, genre),
		JSONSchema:   true,
		MaxTokens:    16384,
		Temperature:  0.7,
		RequiredCaps: []llm.ModelCapability{llm.CapJSON, llm.CapCreative},
	})
	if err != nil {
		return nil, fmt.Errorf("builder LLM call: %w", err)
	}

	cleaned := llm.CleanJSON(resp.Text)
	out, err := parseLenientBuilderOutput(cleaned)
	if err != nil {
		return nil, fmt.Errorf("parse builder output: %w (raw: %.300s)", err, cleaned)
	}

	return out, nil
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

func parseLenientBuilderOutput(raw string) (*BuilderOutput, error) {
	coerced := coerceJSON(raw)
	var out BuilderOutput
	if err := json.Unmarshal([]byte(coerced), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

const builderSystemPrompt = `You are an expert tabletop RPG scene designer. You create vivid, tactically interesting locations with memorable NPCs and meaningful interactive objects. Your scenes have clear spatial layout (zones with adjacency), sensory richness, and hidden depth for players to discover.

Combat encounters should be tactically interesting — use terrain, cover, elevation, and enemy tactics to create dynamic fights rather than simple slugfests.

Always respond with valid JSON matching the requested schema exactly. Do not include any text outside the JSON object.`
