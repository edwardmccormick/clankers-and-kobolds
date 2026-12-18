package inquiry

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/campaignlock"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const systemPrompt = `You are the Game Master for a tabletop RPG. The player is asking a clarifying question — this does NOT consume their turn, advance combat, or mutate the world.

Your role:
- Answer questions about what the player can see, hear, or reasonably know
- If the player asks about something that would require a check, name the ability, skill, and approximate difficulty (easy/moderate/hard/very hard)
- If the player asks whether an action is possible, give honest guidance
- Do not reveal hidden information unless the player could reasonably deduce it
- Be concise: 2-4 sentences

Classify the inquiry into one of these types:
- clarify_scene: questions about surroundings, layout, environment
- clarify_mechanic: questions about rules, what check applies, how something works
- clarify_position: questions about distance, reach, tactical positioning
- inspect_at_glance: looking at something — what is obviously visible without a check
- ask_possibility: "can I do X?" questions
- ask_risk: "how dangerous is X?" questions
- ask_rule: "would this be Athletics or Acrobatics?" questions

Output valid JSON:
{
  "inquiryType": "one of the types above",
  "response": "your answer to the player",
  "mechanicalHint": "if you mentioned a check, summarize here (e.g. 'Investigation (Int) DC 15, hard') or empty string",
  "proposedChecks": [
    {"ability": "intelligence", "skill": "investigation", "dc": 15, "difficulty": "hard", "rationale": "why this check applies"}
  ],
  "suggestedActions": [
    {"label": "short action label", "description": "what this would do", "actionType": "act or say"}
  ]
}

If you mention a specific check or difficulty, include the details in proposedChecks. This creates a contract — a promise the system will respect if the player follows through. If no check is relevant, return an empty proposedChecks array.`

type llmOutput struct {
	InquiryType      string                   `json:"inquiryType"`
	Response         string                   `json:"response"`
	MechanicalHint   string                   `json:"mechanicalHint"`
	ProposedChecks   []domain.ProposedCheck   `json:"proposedChecks"`
	SuggestedActions []domain.SuggestedAction `json:"suggestedActions"`
}

type Service struct {
	router       llm.ModelRouter
	turnRepo     repository.TurnRepo
	memoryRepo   repository.MemoryRepo
	sceneRepo    repository.SceneRepo
	charRepo     repository.CharacterRepo
	messageRepo  repository.MessageRepo
	contractRepo repository.ContractRepo
}

func NewService(router llm.ModelRouter, turnRepo repository.TurnRepo, memoryRepo repository.MemoryRepo, sceneRepo repository.SceneRepo, charRepo repository.CharacterRepo, messageRepo repository.MessageRepo, contractRepo repository.ContractRepo) *Service {
	return &Service{router: router, turnRepo: turnRepo, memoryRepo: memoryRepo, sceneRepo: sceneRepo, charRepo: charRepo, messageRepo: messageRepo, contractRepo: contractRepo}
}

func (s *Service) Ask(ctx context.Context, req domain.SubmitDMInquiryRequest) (*domain.SubmitDMInquiryResponse, error) {
	release, err := campaignlock.Acquire(ctx, req.CampaignID)
	if err != nil {
		return nil, fmt.Errorf("wait for campaign: %w", err)
	}
	defer release()

	scene, err := s.sceneRepo.Get(ctx, req.SceneID)
	if err != nil {
		return nil, fmt.Errorf("load scene: %w", err)
	}
	character, err := s.charRepo.Get(ctx, req.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("load character: %w", err)
	}
	if err := character.CheckScene(req.SceneID); err != nil {
		return nil, err
	}

	var memories []domain.MemoryEntry
	if mems, err := s.memoryRepo.ListByCampaign(ctx, req.CampaignID); err == nil {
		memories = mems
	}

	userPrompt := buildUserPrompt(scene, character, memories, req.Question)

	resp, err := s.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseDMInquiry,
		System:      systemPrompt,
		Prompt:      userPrompt,
		JSONSchema:  true,
		Temperature: 0.5,
		MaxTokens:   1024,
	})
	if err != nil {
		return nil, fmt.Errorf("inquiry LLM call failed: %w", err)
	}

	var parsed llmOutput
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse inquiry JSON: %w (raw: %s)", err, resp.Text)
	}

	inquiryType := classifyInquiryType(parsed.InquiryType)

	// Create a turn record to anchor messages (inquiry marker)
	turnReq := domain.SubmitTurnRequest{
		CampaignID:  req.CampaignID,
		CharacterID: req.CharacterID,
		SceneID:     req.SceneID,
		Do:          "[inquiry]",
	}
	turn, err := s.turnRepo.Create(ctx, turnReq)
	if err != nil {
		return nil, fmt.Errorf("create inquiry turn: %w", err)
	}

	var messages []domain.GameMessage

	messages = append(messages, domain.GameMessage{
		TurnID:     turn.ID,
		Speaker:    domain.SpeakerPlayer,
		SpeakerName: "You",
		Content:    "[Ask] " + req.Question,
		Visibility: domain.VisibilityPlayer,
		CreatedAt:  time.Now(),
	})

	messages = append(messages, domain.GameMessage{
		TurnID:     turn.ID,
		Speaker:    domain.SpeakerDM,
		SpeakerName: "Dungeon Master",
		Content:    parsed.Response,
		Visibility: domain.VisibilityPlayer,
		CreatedAt:  time.Now(),
	})

	if parsed.MechanicalHint != "" {
		messages = append(messages, domain.GameMessage{
			TurnID:     turn.ID,
			Speaker:    domain.SpeakerRules,
			SpeakerName: "Rules",
			Content:    parsed.MechanicalHint,
			Visibility: domain.VisibilityPlayer,
			CreatedAt:  time.Now(),
		})
	}

	if err := s.messageRepo.CreateMany(ctx, messages); err != nil {
		return nil, fmt.Errorf("save inquiry messages: %w", err)
	}

	guidanceContent := fmt.Sprintf("Player asked: %q — GM answered: %s", req.Question, parsed.Response)
	if parsed.MechanicalHint != "" {
		guidanceContent += fmt.Sprintf(" [Mechanical hint: %s]", parsed.MechanicalHint)
	}
	_ = s.memoryRepo.Create(ctx, &domain.MemoryEntry{
		CampaignID: req.CampaignID,
		Type:       "gm_guidance",
		Content:    guidanceContent,
	})

	// Create DM contract if proposed checks were returned
	var contracts []domain.DMContract
	if len(parsed.ProposedChecks) > 0 && s.contractRepo != nil {
		contract := domain.DMContract{
			CampaignID:     req.CampaignID,
			SceneID:        req.SceneID,
			Scope:          inferScope(req.Question),
			ExpiresOn:      domain.ExpirySceneChange,
			PlayerPrompt:   req.Question,
			DMResponse:     parsed.Response,
			ProposedChecks: parsed.ProposedChecks,
			Active:         true,
		}
		if err := s.contractRepo.Create(ctx, &contract); err == nil {
			contracts = append(contracts, contract)
		}
	}

	return &domain.SubmitDMInquiryResponse{
		InquiryID:        turn.ID,
		InquiryType:      inquiryType,
		Messages:         messages,
		Contracts:        contracts,
		SuggestedActions: parsed.SuggestedActions,
	}, nil
}

func inferScope(question string) string {
	return "general"
}

func classifyInquiryType(raw string) domain.DMInquiryType {
	switch domain.DMInquiryType(raw) {
	case domain.InquiryClarifyScene,
		domain.InquiryClarifyMechanic,
		domain.InquiryClarifyPosition,
		domain.InquiryInspectAtGlance,
		domain.InquiryAskPossibility,
		domain.InquiryAskRisk,
		domain.InquiryAskRule:
		return domain.DMInquiryType(raw)
	default:
		return domain.InquiryClarifyScene
	}
}

func buildUserPrompt(scene *domain.Scene, character *domain.PlayerCharacter, memories []domain.MemoryEntry, question string) string {
	var b strings.Builder

	fmt.Fprintf(&b, "Scene: %s\n%s\n\n", scene.Title, scene.Summary)

	b.WriteString("Entities present:\n")
	hasEntities := false
	for _, e := range scene.Entities {
		if !e.Visible {
			continue
		}
		pos := "general"
		if e.CurrentZoneID != "" {
			pos = e.CurrentZoneID
		}
		fmt.Fprintf(&b, "- %s (%s, %s, position: %s)\n", e.Name, e.Kind, e.Disposition, pos)
		hasEntities = true
	}
	if !hasEntities {
		b.WriteString("None visible\n")
	}

	b.WriteString("\nObjects:\n")
	if len(scene.Objects) > 0 {
		for _, o := range scene.Objects {
			fmt.Fprintf(&b, "- %s: %s\n", o.Name, o.Description)
		}
	} else {
		b.WriteString("None\n")
	}

	b.WriteString("\nExits:\n")
	for _, ex := range scene.Exits {
		locked := ""
		if ex.Locked {
			locked = " [locked]"
		}
		fmt.Fprintf(&b, "- %s: %s%s\n", ex.Direction, ex.Description, locked)
	}

	fmt.Fprintf(&b, "\nPlayer character: %s (Level %d %s %s), HP: %d/%d, AC: %d\n",
		character.Name, character.Level, character.Ancestry, character.ClassName,
		character.HP.Current, character.HP.Max, character.ArmorClass)

	if character.Position.ZoneID != "" {
		fmt.Fprintf(&b, "Tactical position: %s\n", character.Position.ZoneID)
	}

	if len(memories) > 0 {
		b.WriteString("\nMemories:\n")
		for _, m := range memories {
			fmt.Fprintf(&b, "[%s] %s\n", m.Type, m.Content)
		}
	}

	fmt.Fprintf(&b, "\nPlayer's question: %q\n", question)
	return b.String()
}
