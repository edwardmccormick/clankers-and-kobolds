package intent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const classifierPrompt = `You are a constrained action classifier for a D&D 5e tabletop RPG engine. Given the player's input and scene context, classify their intent using ONLY the allowed vocabularies below.

## Allowed BasicAction values:
none, talk, move, inspect, use_object, attack, defend, hide, sneak, cast, help, wait, search, travel, ask_dm

## Allowed DNDAction values (for combat/tactical situations):
attack, cast_spell, dash, disengage, dodge, help, hide, ready, search, use_object, grapple, shove, improvise

## Allowed Ability values:
strength, dexterity, constitution, intelligence, wisdom, charisma

## Allowed Skill values:
acrobatics, animal_handling, arcana, athletics, deception, history, insight, intimidation, investigation, medicine, nature, perception, performance, persuasion, religion, sleight_of_hand, stealth, survival

Output valid JSON:
{
  "inputMode": "say|act|ask_dm",
  "turnTerminating": true,
  "inWorld": true,
  "basicAction": "one of the allowed BasicAction values",
  "dndAction": "one of the allowed DNDAction values, or null if not combat",
  "proposedCheck": {
    "ability": "one of the allowed Ability values",
    "skill": "one of the allowed Skill values, or empty",
    "dc": 0,
    "difficulty": "easy|moderate|hard|very_hard",
    "rationale": "why this check"
  },
  "targets": [
    {"entityId": "id if known", "objectId": "id if known", "name": "target name"}
  ],
  "requiresClarify": false,
  "clarifyingQuestion": "",
  "confidence": 0.9,
  "rationale": "brief explanation of classification"
}

Rules:
- proposedCheck can be null if no check is needed
- dndAction can be null outside combat
- "improvise" is a valid dndAction for creative or unusual actions
- turnTerminating is false only for ask_dm inputMode
- Use ONLY the values listed above — do not invent new categories`

func (p *Parser) Classify(ctx context.Context, sceneSummary, entityList, objectList, characterSummary, say, do, inputMode string) (*domain.IntentResult, error) {
	userPrompt := fmt.Sprintf(`Scene: %s

Entities: %s

Objects: %s

Character: %s

Input mode: %s
Player says: %q
Player does: %q

Classify using the constrained vocabulary. Output valid JSON only.`,
		sceneSummary, entityList, objectList, characterSummary, inputMode, say, do)

	resp, err := p.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseIntent,
		System:      classifierPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.2,
		MaxTokens:   1024,
	})
	if err != nil {
		return nil, fmt.Errorf("intent classifier LLM call failed: %w", err)
	}

	var result domain.IntentResult
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &result); err != nil {
		return nil, fmt.Errorf("failed to parse intent result JSON: %w (raw: %s)", err, resp.Text)
	}

	validateIntentResult(&result)
	return &result, nil
}

func validateIntentResult(r *domain.IntentResult) {
	if !domain.IsValidBasicAction(r.BasicAction) {
		r.BasicAction = domain.BasicActionNone
	}

	if r.DNDAction != nil && !domain.IsValidDNDAction(*r.DNDAction) {
		improvise := domain.DNDActionImprovise
		r.DNDAction = &improvise
	}

	if r.ProposedCheck != nil {
		if !domain.IsValidAbility(domain.Ability(r.ProposedCheck.Ability)) {
			r.ProposedCheck = nil
		} else if r.ProposedCheck.Skill != "" && !domain.IsValidSkill(domain.SkillName(r.ProposedCheck.Skill)) {
			r.ProposedCheck.Skill = ""
		}
	}

	if r.ProposedSave != nil {
		if !domain.IsValidAbility(domain.Ability(r.ProposedSave.Ability)) {
			r.ProposedSave = nil
		}
	}

	switch r.InputMode {
	case domain.InputSay, domain.InputAct, domain.InputAskDM:
	default:
		r.InputMode = domain.InputAct
	}

	if r.InputMode == domain.InputAskDM {
		r.TurnTerminating = false
	}
}
