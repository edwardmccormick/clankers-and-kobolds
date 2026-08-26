package expansion

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const proposerPrompt = `You are a procedural content generator for a tabletop RPG. Given the context (campaign state, player intent, available expansion seeds, tone, and constraints), propose new content that coherently extends the world.

You may propose one of these kinds:
- propose_scene: A new location the player can explore
- propose_npc: A new NPC the player can interact with
- propose_location: A new area within the current scene
- propose_hook: A new story hook or quest lead
- propose_encounter: A new encounter (combat or social)
- propose_clue: A new clue that connects to existing mysteries
- propose_complication: A complication that raises stakes
- propose_object: A new interactable object

Guidelines:
- Connect to existing open loops or expansion seeds when possible
- Maintain the established tone and genre
- "Not every crow is a god" — resist making every incidental detail secretly important
- New content should create playable next actions for the player
- Do not reveal hidden facts prematurely
- Do not provide overpowered rewards or easy conflict bypass

Output valid JSON:
{
  "kind": "propose_scene|propose_npc|...",
  "summary": "brief description of what's being proposed",
  "rationale": "why this fits the current situation",
  "newEntities": [],
  "newObjects": [],
  "newClues": [],
  "newHooks": [],
  "riskFlags": []
}`

type Proposer struct {
	router llm.ModelRouter
}

func NewProposer(router llm.ModelRouter) *Proposer {
	return &Proposer{router: router}
}

func (p *Proposer) Propose(ctx context.Context, req domain.ProceduralRequest) (*domain.ProceduralProposal, error) {
	if p.router == nil {
		return nil, fmt.Errorf("no LLM provider available for proposal generation")
	}

	reqJSON, _ := json.Marshal(req)
	resp, err := p.router.Complete(ctx, llm.ModelRequest{
		UseCase:     llm.UseExpansion,
		System:      proposerPrompt,
		Prompt:      string(reqJSON),
		JSONSchema:  true,
		Temperature: 0.7,
		MaxTokens:   2048,
	})
	if err != nil {
		return nil, fmt.Errorf("proposal LLM call failed: %w", err)
	}

	var proposal domain.ProceduralProposal
	cleaned := llm.CleanJSON(resp.Text)
	if err := json.Unmarshal([]byte(cleaned), &proposal); err != nil {
		return nil, fmt.Errorf("failed to parse proposal JSON: %w (raw: %s)", err, resp.Text)
	}

	return &proposal, nil
}
