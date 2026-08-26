package intent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const systemPrompt = `You are an action parser for a tabletop RPG engine. Convert player speech and action into structured intents. Do not narrate. Do not resolve outcomes. Do not invent facts.

You will receive:
- The current scene description and entities present
- The player character's state
- What the player said (speech) and/or did (action)

You must output valid JSON with this structure:
{
  "speechActs": [
    {
      "targetEntityId": "entity id if targeting a specific entity, or empty",
      "targetName": "name of who they're speaking to, or empty",
      "content": "what they said",
      "intent": "deescalate|threaten|persuade|deceive|ask_question|inform|command|greet|taunt"
    }
  ],
  "actionIntents": [
    {
      "type": "move|inspect|attack|use_object|sneak|defend|help|wait|talk|cast",
      "description": "brief description of the action",
      "targetEntityIds": ["entity ids involved"],
      "targetObjectIds": ["object ids involved"],
      "riskLevel": "low|medium|high"
    }
  ],
  "ambiguity": {
    "requiresClarification": false,
    "question": ""
  }
}

Rules:
- If the player's action is vague or could mean multiple things, set requiresClarification to true and provide a clarifying question.
- Map speech to the most specific intent category.
- Only include targetEntityId/targetObjectIds if you can match them to provided entity/object IDs.
- Risk level: low = routine action, medium = some uncertainty, high = dangerous or contested.
- Do not add actions the player did not describe. Do not infer hidden intentions.`

type Parser struct {
	router llm.ModelRouter
}

func NewParser(router llm.ModelRouter) *Parser {
	return &Parser{router: router}
}

func (p *Parser) Parse(ctx context.Context, sceneSummary, entityList, objectList, characterSummary, say, do, recentHistory, memorySummary string) (*domain.ParsedIntent, llm.ModelInfo, error) {
	historyBlock := ""
	if recentHistory != "" {
		historyBlock = fmt.Sprintf("\n%s\n", recentHistory)
	}
	memoryBlock := ""
	if memorySummary != "" {
		memoryBlock = fmt.Sprintf("\n%s\n", memorySummary)
	}

	userPrompt := fmt.Sprintf(`Current scene:
%s

Entities present:
%s

Objects present:
%s

Player character:
%s
%s%s
Player says: %q
Player does: %q

Parse the player's speech and actions into structured intents. Output valid JSON only.`,
		sceneSummary, entityList, objectList, characterSummary, historyBlock, memoryBlock, say, do)

	resp, err := p.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseIntent,
		System:      systemPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.2,
		MaxTokens:   2048,
	})
	if err != nil {
		return nil, llm.ModelInfo{}, fmt.Errorf("intent parser LLM call failed: %w", err)
	}

	info := resp.Info()
	var parsed domain.ParsedIntent
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return nil, info, fmt.Errorf("failed to parse intent JSON: %w (raw: %s)", err, resp.Text)
	}

	return &parsed, info, nil
}
