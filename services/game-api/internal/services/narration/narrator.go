package narration

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

const systemPrompt = `You are the narrator and NPC performer for a tabletop RPG. You must faithfully render the adjudicated result. Do not change the outcome. Do not add unapproved state changes. Do not reveal hidden facts unless included in revealed facts. You may add sensory detail, emotion, and dialogue consistent with the result.

The narrator may decorate. The narrator may not mutate.

Output valid JSON with this structure:
{
  "messages": [
    {
      "speaker": "narrator|npc|dm|rules",
      "speakerName": "name if NPC, empty otherwise",
      "entityId": "entity id if NPC, empty otherwise",
      "content": "the narration text"
    }
  ],
  "journalEntry": "one-sentence summary of what happened this turn"
}

Guidelines:
- Break the response into multiple messages with appropriate speaker types.
- Narrator messages describe the world and consequences.
- NPC messages are dialogue spoken by characters (use their name and dialogue style).
- Rules messages explain mechanical outcomes when helpful.
- DM messages provide guidance or clarification.
- Keep narration evocative but concise. 2-4 sentences per narrator message.
- NPC dialogue should match the character's established dialogue style.
- If stepResults is present, the turn had several parts: narrate them in order and honor each result exactly.
- Follow every line in guidance.`

type Narrator struct {
	router llm.ModelRouter
}

func NewNarrator(router llm.ModelRouter) *Narrator {
	return &Narrator{router: router}
}

type narrationRequest struct {
	SceneSummary string `json:"sceneSummary"`
	Entities     string `json:"entities"`
	Character    string `json:"character"`
	PlayerSay    string `json:"playerSay"`
	PlayerDo     string `json:"playerDo"`
	Resolution   string `json:"resolution"`
	Success      bool   `json:"success"`
	RollResult   string `json:"rollResult,omitempty"`
	StateChanges string `json:"stateChanges,omitempty"`
	Tone         string `json:"tone"`
	// Decision-engine turns: every resolved step, in order, and any
	// rendering constraints (e.g. brief combat speech).
	StepResults []string `json:"stepResults,omitempty"`
	Guidance    []string `json:"guidance,omitempty"`
}

type narrationResponse struct {
	Messages     []narrationMessage `json:"messages"`
	JournalEntry string             `json:"journalEntry"`
}

type narrationMessage struct {
	Speaker     string `json:"speaker"`
	SpeakerName string `json:"speakerName"`
	EntityID    string `json:"entityId"`
	Content     string `json:"content"`
}

func (n *Narrator) Render(ctx context.Context, sceneSummary, entityList, characterSummary, say, do string, outcome *state.Outcome, stateEvents []domain.StateEvent, tone string) (*domain.NarrationOutput, llm.ModelInfo, error) {
	return n.RenderTurn(ctx, sceneSummary, entityList, characterSummary, say, do, outcome, stateEvents, tone, nil, nil)
}

// RenderTurn narrates a turn that resolved several steps. outcome is the
// primary step (it sets the headline resolution); stepResults describes each
// step's adjudicated result; guidance constrains the rendering.
func (n *Narrator) RenderTurn(ctx context.Context, sceneSummary, entityList, characterSummary, say, do string, outcome *state.Outcome, stateEvents []domain.StateEvent, tone string, stepResults, guidance []string) (*domain.NarrationOutput, llm.ModelInfo, error) {
	req := narrationRequest{
		StepResults:  stepResults,
		Guidance:     guidance,
		SceneSummary: sceneSummary,
		Entities:     entityList,
		Character:    characterSummary,
		PlayerSay:    say,
		PlayerDo:     do,
		Resolution:   string(outcome.Resolution),
		Success:      outcome.Success,
		Tone:         tone,
	}

	if outcome.Roll != nil {
		req.RollResult = fmt.Sprintf("%s = %d (natural: %v, purpose: %s)",
			outcome.Roll.Formula, outcome.Roll.Total, outcome.Roll.Natural, outcome.Roll.Purpose)
	}

	if len(stateEvents) > 0 {
		changes := make([]string, len(stateEvents))
		for i, e := range stateEvents {
			changes[i] = fmt.Sprintf("%s: %v -> %v", e.Type, e.Before, e.After)
		}
		req.StateChanges = strings.Join(changes, "; ")
	}

	reqJSON, _ := json.Marshal(req)

	resp, err := n.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseNarration,
		System:      systemPrompt,
		Prompt:      string(reqJSON),
		JSONSchema:  true,
		Temperature: 0.7,
		MaxTokens:   2048,
	})
	if err != nil {
		return nil, llm.ModelInfo{}, fmt.Errorf("narrator LLM call failed: %w", err)
	}

	info := resp.Info()
	var narResp narrationResponse
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &narResp); err != nil {
		return nil, info, fmt.Errorf("failed to parse narration JSON: %w (raw: %s)", err, resp.Text)
	}

	messages := make([]domain.GameMessage, len(narResp.Messages))
	for i, m := range narResp.Messages {
		messages[i] = domain.GameMessage{
			Speaker:     domain.MessageSpeaker(m.Speaker),
			SpeakerName: m.SpeakerName,
			EntityID:    m.EntityID,
			Content:     m.Content,
			Visibility:  domain.VisibilityPlayer,
		}
	}

	return &domain.NarrationOutput{
		Messages:     messages,
		JournalEntry: narResp.JournalEntry,
	}, info, nil
}

const zoneNamePrompt = `You name a new tactical position a player just moved to in a tabletop RPG scene. Reply with ONLY the name: 1-4 words, title case, no punctuation, no quotes. Examples: Chandelier, Behind The Bar, Collapsed Pillar.`

// NameZone names a new position for the decision engine. The LLM supplies
// only the name; the zone's mechanics are decided in Go.
func (n *Narrator) NameZone(ctx context.Context, sceneSummary, say, do string) (string, error) {
	resp, err := n.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseNarration,
		System:      zoneNamePrompt,
		Prompt:      fmt.Sprintf("Scene: %s\nPlayer says: %q\nPlayer does: %q\nName the spot the player moves to.", sceneSummary, say, do),
		Temperature: 0.3,
		MaxTokens:   20,
	})
	if err != nil {
		return "", err
	}
	name := strings.Trim(strings.TrimSpace(resp.Text), "\"'.")
	if name == "" || len(name) > 40 || strings.Contains(name, "\n") {
		return "", fmt.Errorf("unusable zone name %q", resp.Text)
	}
	return name, nil
}

const clarifyPrompt = `You are the Dungeon Master. The rules engine could not tell what the player meant. Ask ONE short, in-character clarifying question (one sentence) that resolves the listed uncertainties. Offer the likely options. Do not narrate any outcome. Reply with only the question.`

// Clarify writes a clarifying question when a template can't cover it.
func (n *Narrator) Clarify(ctx context.Context, sceneSummary, entityList, say, do string, reasons []string) (string, error) {
	resp, err := n.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseNarration,
		System:      clarifyPrompt,
		Prompt:      fmt.Sprintf("Scene: %s\nCreatures: %s\nPlayer says: %q\nPlayer does: %q\nUncertain: %s", sceneSummary, entityList, say, do, strings.Join(reasons, "; ")),
		Temperature: 0.4,
		MaxTokens:   120,
	})
	if err != nil {
		return "", err
	}
	q := strings.TrimSpace(resp.Text)
	if q == "" {
		return "", fmt.Errorf("empty clarification")
	}
	return q, nil
}
