package boundary

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const detectorPrompt = `You are a boundary detector for a tabletop RPG runtime. Given the player's intended action and the current scene state, determine whether the action falls within known content, can be expanded into new content, or must be blocked.

Classify the action as one of:
- "known": The action targets existing scene content (entities, objects, exits, established facts)
- "expandable": The action targets something not in current content but could plausibly exist. Most creative or exploratory actions are expandable. Default to expandable when unsure.
- "blocked": The action MUST be blocked. Only use this for:
  * Genre violations (sci-fi tech in pure fantasy, etc.)
  * Physics violations (teleporting without magic, etc.)
  * Safety violations (real-world harm, etc.)
  * Hard canon contradictions (contradicts established facts)
  * Trivializing stakes (instant win buttons, deus ex machina)

IMPORTANT: Most unusual actions should be "expandable", not "blocked". Players being creative is good. Only block when the action would break the game's integrity.

Output valid JSON:
{
  "status": "known|expandable|blocked",
  "reason": "brief explanation"
}`

type Detector struct {
	router llm.ModelRouter
}

func NewDetector(router llm.ModelRouter) *Detector {
	return &Detector{router: router}
}

func (d *Detector) Check(ctx context.Context, sceneSummary, entityList, objectList string, intent *domain.ParsedIntent) (*domain.BoundaryCheck, error) {
	if d.router == nil {
		return &domain.BoundaryCheck{Status: domain.BoundaryKnown, Reason: "no LLM available"}, nil
	}

	if intent == nil || isKnownAction(intent) {
		return &domain.BoundaryCheck{Status: domain.BoundaryKnown, Reason: "action targets known content"}, nil
	}

	intentJSON, _ := json.Marshal(intent)
	userPrompt := fmt.Sprintf("Scene: %s\nEntities: %s\nObjects: %s\nPlayer intent: %s",
		sceneSummary, entityList, objectList, string(intentJSON))

	resp, err := d.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseCritic,
		System:      detectorPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.1,
		MaxTokens:   256,
	})
	if err != nil {
		return &domain.BoundaryCheck{Status: domain.BoundaryKnown, Reason: "LLM call failed, defaulting to known"}, nil
	}

	var result domain.BoundaryCheck
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return &domain.BoundaryCheck{Status: domain.BoundaryKnown, Reason: "parse failed, defaulting to known"}, nil
	}

	return &result, nil
}

func isKnownAction(intent *domain.ParsedIntent) bool {
	for _, ai := range intent.ActionIntents {
		if len(ai.TargetEntityIDs) > 0 || len(ai.TargetObjectIDs) > 0 {
			return true
		}
		t := strings.ToLower(ai.Type)
		if t == "talk" || t == "wait" || t == "defend" || t == "help" {
			return true
		}
	}
	return false
}
