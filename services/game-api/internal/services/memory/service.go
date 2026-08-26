package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

const systemPrompt = `You are a memory extraction service for a tabletop RPG. Given the turn outcome, extract any memorable facts that should be remembered for future turns.

Output valid JSON with this structure:
{
  "memories": [
    {
      "type": "fact_learned|relationship_changed|location_visited|item_acquired|clue_discovered",
      "content": "concise description of what happened or was learned"
    }
  ]
}

Memory types:
- fact_learned: player discovered new information about the world
- relationship_changed: an NPC's attitude or relationship with the player changed
- location_visited: player entered a new area or discovered a location
- item_acquired: player obtained, lost, or used a significant item
- clue_discovered: player found a clue related to a mystery or quest

Guidelines:
- Only extract genuinely memorable facts, not routine actions.
- Keep content concise — one sentence per memory.
- If nothing memorable happened, return an empty memories array.
- Do not duplicate information already in the provided memories list.`

type Service struct {
	router     llm.ModelRouter
	memoryRepo repository.MemoryRepo
}

func NewService(router llm.ModelRouter, memoryRepo repository.MemoryRepo) *Service {
	return &Service{router: router, memoryRepo: memoryRepo}
}

type extractionRequest struct {
	SceneSummary   string   `json:"sceneSummary"`
	Character      string   `json:"character"`
	PlayerSay      string   `json:"playerSay,omitempty"`
	PlayerDo       string   `json:"playerDo,omitempty"`
	Outcome        string   `json:"outcome"`
	JournalEntry   string   `json:"journalEntry"`
	ExistingMemory []string `json:"existingMemories"`
}

type extractionResponse struct {
	Memories []memoryItem `json:"memories"`
}

type memoryItem struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

func (s *Service) Update(ctx context.Context, campaignID, turnID string, sceneSummary, charSummary, say, do string, outcome *state.Outcome, narration *domain.NarrationOutput, existing []domain.MemoryEntry) ([]domain.MemoryEntry, error) {
	if narration != nil && narration.JournalEntry != "" {
		journal := domain.MemoryEntry{
			CampaignID: campaignID,
			TurnID:     turnID,
			Type:       "journal",
			Content:    narration.JournalEntry,
		}
		if err := s.memoryRepo.Create(ctx, &journal); err != nil {
			log.Printf("failed to save journal entry: %v", err)
		}
	}

	if s.router == nil {
		return nil, nil
	}

	existingContent := make([]string, len(existing))
	for i, e := range existing {
		existingContent[i] = fmt.Sprintf("[%s] %s", e.Type, e.Content)
	}

	req := extractionRequest{
		SceneSummary:   sceneSummary,
		Character:      charSummary,
		PlayerSay:      say,
		PlayerDo:       do,
		Outcome:        fmt.Sprintf("resolution: %s, success: %v", outcome.Resolution, outcome.Success),
		ExistingMemory: existingContent,
	}
	if narration != nil {
		req.JournalEntry = narration.JournalEntry
	}

	reqJSON, _ := json.Marshal(req)

	resp, err := s.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseSummary,
		System:      systemPrompt,
		Prompt:      string(reqJSON),
		JSONSchema:  true,
		Temperature: 0.3,
		MaxTokens:   1024,
	})
	if err != nil {
		return nil, fmt.Errorf("memory extraction LLM call failed: %w", err)
	}

	var extracted extractionResponse
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &extracted); err != nil {
		return nil, fmt.Errorf("failed to parse memory JSON: %w (raw: %s)", err, resp.Text)
	}

	var entries []domain.MemoryEntry
	for _, m := range extracted.Memories {
		entries = append(entries, domain.MemoryEntry{
			CampaignID: campaignID,
			TurnID:     turnID,
			Type:       m.Type,
			Content:    m.Content,
		})
	}

	if len(entries) > 0 {
		if err := s.memoryRepo.CreateMany(ctx, entries); err != nil {
			return nil, fmt.Errorf("save memories: %w", err)
		}
	}

	return entries, nil
}
