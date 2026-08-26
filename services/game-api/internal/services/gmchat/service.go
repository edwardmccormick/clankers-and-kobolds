package gmchat

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const systemPrompt = `You are the Game Master for a tabletop RPG. The player is asking a clarifying question outside of the normal turn flow. Answer in character as a helpful GM.

Your role:
- Answer questions about what the player can see, hear, or reasonably know.
- If the player asks about something that would require a check, tell them what kind of check and roughly what difficulty. Be specific: name the ability, skill, and approximate DC.
- If the player asks whether an action is possible, give honest guidance.
- Do not reveal hidden information unless the player could reasonably deduce it.
- Be concise and helpful. 2-4 sentences is ideal.
- Stay consistent with any previous GM guidance given in this campaign.

Output valid JSON:
{
  "response": "your answer to the player's question",
  "mechanicalHint": "optional: if you mentioned a check, summarize it here — e.g. 'Perception (Wis) DC 12' or empty string if no mechanic was discussed",
  "suggestedAction": "optional: a brief suggestion for what the player could do next, or empty string"
}`

type Service struct {
	router     llm.ModelRouter
	memoryRepo repository.MemoryRepo
	sceneRepo  repository.SceneRepo
	charRepo   repository.CharacterRepo
}

func NewService(router llm.ModelRouter, memoryRepo repository.MemoryRepo, sceneRepo repository.SceneRepo, charRepo repository.CharacterRepo) *Service {
	return &Service{router: router, memoryRepo: memoryRepo, sceneRepo: sceneRepo, charRepo: charRepo}
}

type AskRequest struct {
	CampaignID  string `json:"campaignId"`
	CharacterID string `json:"characterId"`
	SceneID     string `json:"sceneId"`
	Question    string `json:"question"`
}

type AskResponse struct {
	Response        string `json:"response"`
	MechanicalHint  string `json:"mechanicalHint,omitempty"`
	SuggestedAction string `json:"suggestedAction,omitempty"`
}

type llmResponse struct {
	Response        string `json:"response"`
	MechanicalHint  string `json:"mechanicalHint"`
	SuggestedAction string `json:"suggestedAction"`
}

func (s *Service) Ask(ctx context.Context, req AskRequest) (*AskResponse, error) {
	scene, err := s.sceneRepo.Get(ctx, req.SceneID)
	if err != nil {
		return nil, fmt.Errorf("load scene: %w", err)
	}
	character, err := s.charRepo.Get(ctx, req.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("load character: %w", err)
	}

	var memories []domain.MemoryEntry
	if mems, err := s.memoryRepo.ListByCampaign(ctx, req.CampaignID); err == nil {
		memories = mems
	}

	var memoryLines []string
	for _, m := range memories {
		memoryLines = append(memoryLines, fmt.Sprintf("[%s] %s", m.Type, m.Content))
	}

	entityList := formatEntities(scene)

	userPrompt := fmt.Sprintf(`Scene: %s
%s

Entities present:
%s

Player character: %s (Level %d %s %s), HP: %d/%d, AC: %d
Tactical position: %s

%sPlayer's question: %q`,
		scene.Title, scene.Summary,
		entityList,
		character.Name, character.Level, character.Ancestry, character.ClassName,
		character.HP.Current, character.HP.Max, character.ArmorClass,
		zoneDisplay(character.Position.ZoneID),
		formatMemoryBlock(memoryLines),
		req.Question,
	)

	resp, err := s.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseNPCDialogue,
		System:      systemPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.5,
		MaxTokens:   1024,
	})
	if err != nil {
		return nil, fmt.Errorf("GM chat LLM call failed: %w", err)
	}

	var parsed llmResponse
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse GM chat JSON: %w (raw: %s)", err, resp.Text)
	}

	// Store as gm_guidance memory so the adjudicator sees it
	guidanceContent := fmt.Sprintf("Player asked: %q — GM answered: %s", req.Question, parsed.Response)
	if parsed.MechanicalHint != "" {
		guidanceContent += fmt.Sprintf(" [Mechanical hint: %s]", parsed.MechanicalHint)
	}
	_ = s.memoryRepo.Create(ctx, &domain.MemoryEntry{
		CampaignID: req.CampaignID,
		Type:       "gm_guidance",
		Content:    guidanceContent,
	})

	return &AskResponse{
		Response:        parsed.Response,
		MechanicalHint:  parsed.MechanicalHint,
		SuggestedAction: parsed.SuggestedAction,
	}, nil
}

func formatEntities(scene *domain.Scene) string {
	var lines []string
	for _, e := range scene.Entities {
		if !e.Visible {
			continue
		}
		pos := "general"
		if e.CurrentZoneID != "" {
			pos = e.CurrentZoneID
		}
		lines = append(lines, fmt.Sprintf("- %s (%s, %s, position: %s)", e.Name, e.Kind, e.Disposition, pos))
	}
	if len(lines) == 0 {
		return "None visible"
	}
	return strings.Join(lines, "\n")
}

func zoneDisplay(zoneID string) string {
	if zoneID == "" {
		return "general (no specific position)"
	}
	return zoneID
}

func formatMemoryBlock(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return fmt.Sprintf("Memories:\n%s\n\n", strings.Join(lines, "\n"))
}
