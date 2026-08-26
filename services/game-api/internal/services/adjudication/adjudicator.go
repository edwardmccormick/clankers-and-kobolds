package adjudication

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const systemPrompt = `You are a strict tabletop referee. Given the current state and parsed intent, decide whether the action is possible and what mechanic is required.

IMPORTANT: Most actions do NOT require a roll. Only require a roll when there is genuine uncertainty AND meaningful consequence for failure. A competent adventurer doing routine tasks in safe conditions = automatic_success.

Action types and their typical resolutions:
- move: Almost always automatic_success. Walking through a door, going down stairs, crossing a room = automatic_success with scene_changed. Only requires a check if terrain is treacherous or movement is contested.
- inspect: Usually automatic_success if visible and accessible. Requires perception/investigation check only if hidden or obscured.
- attack: Always attack_roll.
- use_object: Usually automatic_success for simple interactions. Requires a check only for complex/risky uses (picking a lock, disarming a trap).
- sneak: Usually ability_check (stealth).
- defend: Usually automatic_success for taking a defensive stance.
- help: Usually automatic_success or conversation_only.
- wait: Always automatic_success.
- talk: Usually conversation_only. Requires check only when actively trying to change someone's mind.
- cast: Depends on the spell and situation.

If an action doesn't fit these categories, default to automatic_success unless there is a specific reason it could fail.

## Zones — Tactical Positioning

A "zone" is a TACTICAL POSITION within a scene, NOT a sub-location. The scene is the location (a tavern, a crypt, a forest clearing). Zones represent WHERE in the scene someone is positioned for combat purposes.

- Most of the time, zones are irrelevant. A player just walking around a scene has no specific zone.
- Zones matter when: combat starts, a player takes a specific tactical position ("I duck behind the bar", "I climb onto the chandelier"), or positioning affects what actions are possible.
- Same zone = melee range. Different zones = must use ranged attacks or move first. No zone (general position) = melee range with anyone else who also has no zone.
- You can CREATE new zones dynamically with zone_created when a player takes a novel tactical position (e.g., "I swing up onto the chandelier" creates a new elevated zone). Set the field to an adjacent zone ID if applicable.
- You can ASSIGN a zone to a player or entity with zone_assigned when they move to a specific tactical position.
- Only create/assign zones when tactical positioning actually matters. Don't force zone assignments for normal movement.

Output valid JSON with this structure:
{
  "actionPossible": true,
  "reasonIfImpossible": "",
  "resolution": "automatic_success|automatic_failure|ability_check|attack_roll|saving_throw|contest|conversation_only",
  "check": {
    "ability": "strength|dexterity|constitution|intelligence|wisdom|charisma",
    "skill": "athletics|stealth|perception|investigation|persuasion|deception|intimidation|lore",
    "dc": 10,
    "advantageState": "normal|advantage|disadvantage",
    "reason": "why this check is needed"
  },
  "consequences": {
    "onSuccess": ["what happens on success"],
    "onFailure": ["what happens on failure"],
    "onMixed": []
  },
  "stateChangesPreview": [
    {
      "type": "entity_moved|hp_changed|object_state_changed|npc_disposition_changed|condition_added|condition_removed|clock_advanced|entity_departed|scene_changed|zone_created|zone_assigned",
      "targetId": "entity or object id, or 'player' for the player character",
      "field": "field being changed (for zone_created: adjacent zone ID if any)",
      "newValue": "new value (for zone_created: zone name; for zone_assigned: zone ID or name)",
      "description": "human-readable description"
    }
  ]
}

Rules:
- Set check to null if resolution is automatic_success, automatic_failure, or conversation_only.
- DC range: 5 (trivial) to 30 (nearly impossible). Most checks should be 10-20.
- For melee attacks: target must be in the same zone as attacker, or both must have no zone (general position). If in different zones, melee is impossible — suggest ranged attack or movement first.
- When an entity flees, surrenders, or narratively leaves the scene, emit entity_departed to remove them.
- ALWAYS emit stateChangesPreview for movement between scenes. Use scene_changed when the player moves through a scene exit to a different location.
- Do NOT emit entity_moved for walking around within a scene. Only use zone_assigned when the player explicitly takes a tactical position.
- If GM guidance memories are present (prefixed with [gm_guidance]), respect any mechanical hints given (check type, difficulty, etc.) for consistency.
- If scene clues are listed, respect their discovery modes: "automatic" clues are always revealed, "fail_forward" clues are always discovered but failure adds cost/danger/time. Critical clues NEVER result in "you find nothing" — on failure, the information still comes but at a price.
- Resolution modes: automatic_success, automatic_success_with_cost, success_at_cost, partial_success, fail_forward, hard_failure, blocked. Choose the mode BEFORE deciding if a roll is needed. For critical clues, prefer fail_forward over hard_failure.`

type Adjudicator struct {
	router llm.ModelRouter
}

func NewAdjudicator(router llm.ModelRouter) *Adjudicator {
	return &Adjudicator{router: router}
}

func (a *Adjudicator) Plan(ctx context.Context, sceneSummary, entityList, objectList, characterSummary, recentHistory, memorySummary string, intent *domain.ParsedIntent) (*domain.AdjudicationPlan, llm.ModelInfo, error) {
	return a.PlanWithContracts(ctx, sceneSummary, entityList, objectList, characterSummary, recentHistory, memorySummary, intent, nil)
}

func (a *Adjudicator) PlanWithContracts(ctx context.Context, sceneSummary, entityList, objectList, characterSummary, recentHistory, memorySummary string, intent *domain.ParsedIntent, contracts []domain.DMContract) (*domain.AdjudicationPlan, llm.ModelInfo, error) {
	intentJSON, _ := json.Marshal(intent)

	historyBlock := ""
	if recentHistory != "" {
		historyBlock = fmt.Sprintf("\n%s\n", recentHistory)
	}
	memoryBlock := ""
	if memorySummary != "" {
		memoryBlock = fmt.Sprintf("\n%s\n", memorySummary)
	}
	contractBlock := ""
	if len(contracts) > 0 {
		contractBlock = "\nActive DM Contracts (BINDING — you MUST use these checks/DCs when the action matches the contract scope):\n"
		for _, c := range contracts {
			contractBlock += fmt.Sprintf("- Scope: %q, Caveats: %v\n", c.Scope, c.Caveats)
			for _, pc := range c.ProposedChecks {
				contractBlock += fmt.Sprintf("  Check: %s", pc.Ability)
				if pc.Skill != "" {
					contractBlock += fmt.Sprintf(" (%s)", pc.Skill)
				}
				if pc.DC > 0 {
					contractBlock += fmt.Sprintf(", DC %d", pc.DC)
				} else if pc.Difficulty != "" {
					contractBlock += fmt.Sprintf(", difficulty: %s", pc.Difficulty)
				}
				contractBlock += fmt.Sprintf(" — %s\n", pc.Rationale)
			}
			contractBlock += fmt.Sprintf("  Constraints: %v\n", c.Constraints)
		}
		contractBlock += "If the player's action matches a contract scope, you MUST use the proposed check and DC from that contract. If you believe a different check is warranted, output a 'contractDeviation' field explaining why.\n"
	}

	userPrompt := fmt.Sprintf(`Current scene:
%s

Entities present:
%s

Objects present:
%s

Player character:
%s
%s%s%s
Parsed intent:
%s

Determine the resolution for this action. Output valid JSON only.`,
		sceneSummary, entityList, objectList, characterSummary, historyBlock, memoryBlock, contractBlock, string(intentJSON))

	resp, err := a.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseAdjudication,
		System:      systemPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.1,
		MaxTokens:   2048,
	})
	if err != nil {
		return nil, llm.ModelInfo{}, fmt.Errorf("adjudicator LLM call failed: %w", err)
	}

	info := resp.Info()
	cleaned := llm.CleanJSON(resp.Text)

	var plan domain.AdjudicationPlan
	if err := json.Unmarshal([]byte(cleaned), &plan); err != nil {
		var plans []domain.AdjudicationPlan
		if err2 := json.Unmarshal([]byte(cleaned), &plans); err2 == nil && len(plans) > 0 {
			plan = plans[0]
			for _, extra := range plans[1:] {
				plan.Consequences.OnSuccess = append(plan.Consequences.OnSuccess, extra.Consequences.OnSuccess...)
				plan.Consequences.OnFailure = append(plan.Consequences.OnFailure, extra.Consequences.OnFailure...)
				plan.StateChanges = append(plan.StateChanges, extra.StateChanges...)
			}
		} else {
			return nil, info, fmt.Errorf("failed to parse adjudication JSON: %w (raw: %s)", err, resp.Text)
		}
	}

	return &plan, info, nil
}
