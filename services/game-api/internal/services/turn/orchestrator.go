package turn

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/campaignlock"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/adjudication"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/combat"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/complexity"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision/adjudicate"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/dice"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/intent"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/memory"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/narration"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/rules"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

type contextKey string

const UserIDKey contextKey = "userID"
const BudgetKey contextKey = "budget"

type Orchestrator struct {
	TurnRepo     repository.TurnRepo
	MessageRepo  repository.MessageRepo
	EventRepo    repository.EventRepo
	SceneRepo    repository.SceneRepo
	CharRepo     repository.CharacterRepo
	EntityRepo   repository.EntityRepo
	MemoryRepo   repository.MemoryRepo
	ContractRepo repository.ContractRepo
	ClueRepo     repository.ClueRepo
	UsageRepo    repository.UsageRepo

	IntentParser *intent.Parser
	Adjudicator  *adjudication.Adjudicator
	Narrator     *narration.Narrator
	Mutator      *state.Mutator
	Memory       *memory.Service
	Combat       *combat.Service

	// Decision engine (decision-engine-jev.md). When DecisionEngine is
	// EngineJev and Decider is set, intent + adjudication come from the
	// Decider and the Go adjudicator instead of the two LLM calls.
	DecisionEngine string
	Decider        decision.Decider
	DecisionPolicy adjudicate.Policy
}

const (
	EngineJev    = "jev"
	EngineLegacy = "legacy"
)

func modelTag(m llm.ModelInfo) string {
	tag := fmt.Sprintf("[%s:%s]", m.Provider, m.Model)
	if t := m.OllamaTimings; t != nil {
		tag += fmt.Sprintf(" (load=%dms prompt=%dms eval=%dms)", t.LoadMs, t.PromptEvalMs, t.EvalMs)
	}
	return tag
}

func (o *Orchestrator) SubmitTurn(ctx context.Context, req domain.SubmitTurnRequest) (*domain.SubmitTurnResponse, error) {
	release, err := campaignlock.Acquire(ctx, req.CampaignID)
	if err != nil {
		return nil, fmt.Errorf("wait for campaign: %w", err)
	}
	defer release()

	character, err := o.CharRepo.Get(ctx, req.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("load character: %w", err)
	}
	if err := character.CheckScene(req.SceneID); err != nil {
		return nil, err
	}

	// 1. Create turn record
	t, err := o.TurnRepo.Create(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("create turn: %w", err)
	}

	if o.UsageRepo != nil {
		if uid, ok := ctx.Value(UserIDKey).(string); ok && uid != "" {
			_ = o.UsageRepo.Record(ctx, &domain.UsageEvent{
				UserID:     uid,
				CampaignID: req.CampaignID,
				EventType:  domain.UsageAdventureAction,
				Quantity:   1,
			})
		}
	}

	// 2. Load state
	scene, err := o.SceneRepo.Get(ctx, req.SceneID)
	if err != nil {
		return nil, fmt.Errorf("load scene: %w", err)
	}

	// Load recent messages and memories for context
	var recentMessages []domain.GameMessage
	var memories []domain.MemoryEntry
	if msgs, err := o.MessageRepo.ListByCampaign(ctx, req.CampaignID); err == nil {
		start := 0
		if len(msgs) > 20 {
			start = len(msgs) - 20
		}
		recentMessages = msgs[start:]
	}
	if o.MemoryRepo != nil {
		if mems, err := o.MemoryRepo.ListByCampaign(ctx, req.CampaignID); err == nil {
			memories = mems
		}
	}

	// Load active DM contracts for this scene
	var activeContracts []domain.DMContract
	if o.ContractRepo != nil {
		if contracts, err := o.ContractRepo.ListActive(ctx, req.CampaignID, req.SceneID); err == nil {
			activeContracts = contracts
		}
	}

	cls := complexity.Classify(req.Say, req.Do)
	tc := &TurnContext{Scene: scene, Character: character, Request: req, RecentMessages: recentMessages, Memories: memories, Complexity: cls.Complexity}

	// Log raw input
	_ = o.EventRepo.Append(ctx, t.ID, domain.EventPlayerSubmittedTurn, req)
	_ = o.EventRepo.Append(ctx, t.ID, "turn_complexity", map[string]any{
		"complexity": string(cls.Complexity),
		"costClass":  string(cls.Estimate.CostClass),
		"reason":     cls.Estimate.Reason,
		"budget":     cls.Estimate.MaxBudgetUSD,
	})

	var allMessages []domain.GameMessage
	var allRollEvents []domain.RollEvent
	var allStateEvents []domain.StateEvent

	// Player echo messages
	if req.Say != "" {
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerPlayer, SpeakerName: "You",
			Content: req.Say, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
	}
	if req.Do != "" {
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerPlayer, SpeakerName: "You",
			Content: "[Action] " + req.Do, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
	}

	if o.DecisionEngine == EngineJev && o.Decider != nil {
		return o.submitDecisionTurn(ctx, t, tc, activeContracts, allMessages)
	}

	// 3. Parse intent (LLM call #1)
	if o.IntentParser == nil {
		return o.fallbackStubResponse(ctx, t, allMessages)
	}

	parsedIntent, intentModel, err := o.IntentParser.Parse(ctx,
		tc.SceneSummary(), tc.EntityList(), tc.ObjectList(), tc.CharacterSummary(),
		req.Say, req.Do, tc.RecentHistory(), tc.MemorySummary())
	if err != nil {
		log.Printf("intent parsing failed: %v", err)
		return o.errorResponse(ctx, t, allMessages, fmt.Sprintf("Intent parsing failed: %v", err))
	}
	_ = o.EventRepo.Append(ctx, t.ID, domain.EventIntentParsed, map[string]any{
		"intent": parsedIntent,
		"model":  intentModel,
	})

	// Debug: intent parsed
	intentJSON, _ := json.Marshal(parsedIntent)
	allMessages = append(allMessages, domain.GameMessage{
		TurnID: t.ID, Speaker: domain.SpeakerDebug,
		Content:    fmt.Sprintf("%s Intent: %s", modelTag(intentModel), string(intentJSON)),
		Visibility: domain.VisibilityGMDebug, CreatedAt: time.Now(),
	})

	// 4. Check for ambiguity
	if parsedIntent.Ambiguity.RequiresClarification {
		msg := domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerDM, SpeakerName: "Dungeon Master",
			Content: parsedIntent.Ambiguity.Question, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		}
		allMessages = append(allMessages, msg)
		_ = o.MessageRepo.CreateMany(ctx, allMessages)
		return &domain.SubmitTurnResponse{
			TurnID: t.ID, Messages: allMessages,
			RollEvents: allRollEvents, StateEvents: allStateEvents,
		}, nil
	}

	// 5. Adjudicate (LLM call #2) — pass active contracts so adjudicator respects proposed checks
	plan, adjModel, err := o.Adjudicator.PlanWithContracts(ctx,
		tc.SceneSummary(), tc.EntityList(), tc.ObjectList(), tc.CharacterSummary(),
		tc.RecentHistory(), tc.MemorySummary(), parsedIntent, activeContracts)
	if err != nil {
		log.Printf("adjudication failed: %v", err)
		return o.errorResponse(ctx, t, allMessages, fmt.Sprintf("Adjudication failed: %v", err))
	}

	// 6. Validate (deterministic)
	validation := rules.Validate(scene, character, parsedIntent, plan)
	if len(validation.Errors) > 0 {
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerDebug,
			Content:    "Validation: " + fmt.Sprintf("%v", validation.Errors),
			Visibility: domain.VisibilityGMDebug, CreatedAt: time.Now(),
		})
	}
	plan = validation.Adjusted
	_ = o.EventRepo.Append(ctx, t.ID, domain.EventAdjudicationPlanned, map[string]any{
		"plan":  plan,
		"model": adjModel,
	})

	// Debug: adjudication
	planJSON, _ := json.Marshal(plan)
	allMessages = append(allMessages, domain.GameMessage{
		TurnID: t.ID, Speaker: domain.SpeakerDebug,
		Content:    fmt.Sprintf("%s Adjudication: %s", modelTag(adjModel), string(planJSON)),
		Visibility: domain.VisibilityGMDebug, CreatedAt: time.Now(),
	})

	// 6b. Contract deviation transparency
	if plan.ContractDeviation != nil {
		deviationMsg := fmt.Sprintf("The DM previously indicated this would require %s, but the situation has changed: %s",
			plan.ContractDeviation.Original, plan.ContractDeviation.Reason)
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerRules, SpeakerName: "Rules",
			Content: deviationMsg, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
		_ = o.EventRepo.Append(ctx, t.ID, "contract_deviation", plan.ContractDeviation)
	}

	// 7. Roll dice if needed
	var roll *domain.RollEvent
	if plan.RequiresRoll() {
		formula := plan.RollFormula()
		var purpose string
		if plan.Resolution == domain.ResolutionAttackRoll {
			targetName := "target"
			for _, ai := range parsedIntent.ActionIntents {
				if ai.Type != "attack" {
					continue
				}
				for _, tid := range ai.TargetEntityIDs {
					if ent := findEntity(scene, tid); ent != nil {
						targetName = ent.Name
						break
					}
				}
				break
			}
			purpose = fmt.Sprintf("attack roll vs %s", targetName)
		} else if plan.Check != nil {
			skillLabel := plan.Check.Ability
			if plan.Check.Skill != "" {
				skillLabel = plan.Check.Skill
			}
			purpose = fmt.Sprintf("%s check (DC %d)", skillLabel, plan.Check.DC)
		} else {
			purpose = "roll"
		}

		r, err := dice.Roll(formula, purpose)
		if err != nil {
			return nil, fmt.Errorf("dice roll failed: %w", err)
		}
		r.TurnID = t.ID
		roll = r
		allRollEvents = append(allRollEvents, *r)
		_ = o.EventRepo.Append(ctx, t.ID, domain.EventDiceRolled, r)
	}

	// 8. Resolve outcome
	outcome := state.Resolve(plan, roll, character, scene, parsedIntent)

	// 9. Apply state mutations
	stateEvents, err := o.Mutator.Apply(ctx, t.ID, scene, character, outcome)
	if err != nil {
		log.Printf("state mutation failed: %v", err)
	}
	if len(stateEvents) > 0 {
		allStateEvents = append(allStateEvents, stateEvents...)
		_ = o.EventRepo.AppendMany(ctx, t.ID, stateEvents)
	}

	// 9a. Deterministic movement fallback — scene transitions always take
	// priority over zone-level moves. If the intent has a move action and
	// a scene exit matches, apply the scene change even if the mutator
	// already processed a zone-level entity_moved.
	if outcome.Success && parsedIntent != nil {
		hasSceneChange := false
		for _, se := range allStateEvents {
			if se.Type == domain.StateSceneChanged {
				hasSceneChange = true
				break
			}
		}
		if !hasSceneChange {
			if moveEvents := o.resolveMovement(ctx, t.ID, scene, character, parsedIntent); len(moveEvents) > 0 {
				allStateEvents = append(allStateEvents, moveEvents...)
				_ = o.EventRepo.AppendMany(ctx, t.ID, moveEvents)
			}
		}
	}

	// 9b. On successful attack, roll damage and apply HP loss
	if plan.Resolution == domain.ResolutionAttackRoll && outcome.Success && parsedIntent != nil {
		dmgRolls, dmgEvents, dmgMsgs := o.applyAttackDamage(ctx, t.ID, scene, parsedIntent)
		allRollEvents = append(allRollEvents, dmgRolls...)
		allStateEvents = append(allStateEvents, dmgEvents...)
		allMessages = append(allMessages, dmgMsgs...)
	}

	// Dice message for player
	if roll != nil {
		resultText := fmt.Sprintf("%s: %s = %d.", roll.Purpose, roll.Formula, roll.Total)
		if outcome.Success {
			resultText += " Hit!"
		} else {
			resultText += " Miss."
		}
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerDice,
			Content: resultText, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
		if plan.Resolution == domain.ResolutionAttackRoll && outcome.Success && len(allRollEvents) > 1 {
			dmg := allRollEvents[len(allRollEvents)-1]
			allMessages = append(allMessages, domain.GameMessage{
				TurnID: t.ID, Speaker: domain.SpeakerDice,
				Content:    fmt.Sprintf("damage: %s = %d", dmg.Formula, dmg.Total),
				Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
			})
		}
	}

	// 10. Narrate (LLM call #3)
	tone := "balanced"
	narOutput, narModel, err := o.Narrator.Render(ctx,
		tc.SceneSummary(), tc.EntityList(), tc.CharacterSummary(),
		req.Say, req.Do, outcome, stateEvents, tone)
	if err != nil {
		log.Printf("narration failed: %v", err)
		allMessages = append(allMessages, domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerNarrator,
			Content:    "The moment passes... (an error occurred — check the debug message above)",
			Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
	} else {
		for i := range narOutput.Messages {
			narOutput.Messages[i].TurnID = t.ID
			narOutput.Messages[i].CreatedAt = time.Now()
		}
		allMessages = append(allMessages, narOutput.Messages...)
		_ = o.EventRepo.Append(ctx, t.ID, domain.EventNarrationGenerated, map[string]any{
			"narration": narOutput,
			"model":     narModel,
		})
	}

	return o.completeTurn(ctx, t, tc, activeContracts, outcome, narOutput, allMessages, allRollEvents, allStateEvents)
}

// completeTurn runs enemy turns, saves messages, updates memory and expires
// next-turn contracts. Shared by the legacy and decision-engine paths.
func (o *Orchestrator) completeTurn(ctx context.Context, t *domain.Turn, tc *TurnContext, activeContracts []domain.DMContract, outcome *state.Outcome, narOutput *domain.NarrationOutput,
	allMessages []domain.GameMessage, allRollEvents []domain.RollEvent, allStateEvents []domain.StateEvent) (*domain.SubmitTurnResponse, error) {
	req := tc.Request
	// 11. Enemy turns (if combat is active)
	// Enemies in a scene the player just left don't get to act on them.
	// TODO: opportunity attacks when leaving melee without Disengage.
	if o.Combat != nil && !sceneChanged(allStateEvents) {
		enemyActions, combatEvents, err := o.Combat.ResolveEnemyTurns(ctx, t.ID, tc.Scene, tc.Character)
		if err != nil {
			log.Printf("enemy turn resolution failed: %v", err)
		}
		allStateEvents = append(allStateEvents, combatEvents...)
		for _, ea := range enemyActions {
			allMessages = append(allMessages, domain.GameMessage{
				TurnID: t.ID, Speaker: domain.SpeakerRules,
				Content: ea.Message, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
			})
			if ea.Roll != nil {
				allRollEvents = append(allRollEvents, *ea.Roll)
			}
		}
	}

	// Save all messages
	if err := o.MessageRepo.CreateMany(ctx, allMessages); err != nil {
		return nil, fmt.Errorf("save messages: %w", err)
	}

	// Update memory
	if o.Memory != nil {
		if _, err := o.Memory.Update(ctx, req.CampaignID, t.ID,
			tc.SceneSummary(), tc.CharacterSummary(),
			req.Say, req.Do, outcome, narOutput, tc.Memories); err != nil {
			log.Printf("memory update failed: %v", err)
		}
	}

	// Expire next_turn contracts after this turn resolves
	if o.ContractRepo != nil {
		for _, c := range activeContracts {
			if c.ExpiresOn == domain.ExpiryNextTurn {
				if err := o.ContractRepo.Expire(ctx, c.ID); err != nil {
					log.Printf("failed to expire contract %s: %v", c.ID, err)
				}
			}
		}
	}

	return &domain.SubmitTurnResponse{
		TurnID:      t.ID,
		Messages:    allMessages,
		RollEvents:  allRollEvents,
		StateEvents: allStateEvents,
	}, nil
}

func findEntity(scene *domain.Scene, id string) *domain.Entity {
	for i := range scene.Entities {
		if scene.Entities[i].ID == id {
			return &scene.Entities[i]
		}
	}
	return nil
}

func (o *Orchestrator) errorResponse(ctx context.Context, t *domain.Turn, messages []domain.GameMessage, errMsg string) (*domain.SubmitTurnResponse, error) {
	messages = append(messages, domain.GameMessage{
		TurnID: t.ID, Speaker: domain.SpeakerDebug,
		Content:    errMsg,
		Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
	})
	messages = append(messages, domain.GameMessage{
		TurnID: t.ID, Speaker: domain.SpeakerNarrator,
		Content:    "The moment passes... (an error occurred — check the debug message above)",
		Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
	})
	_ = o.MessageRepo.CreateMany(ctx, messages)
	return &domain.SubmitTurnResponse{
		TurnID: t.ID, Messages: messages,
		RollEvents: []domain.RollEvent{}, StateEvents: []domain.StateEvent{},
	}, nil
}

func (o *Orchestrator) resolveMovement(ctx context.Context, turnID string, scene *domain.Scene, character *domain.PlayerCharacter, intent *domain.ParsedIntent) []domain.StateEvent {
	var events []domain.StateEvent
	for _, ai := range intent.ActionIntents {
		if ai.Type != "move" {
			continue
		}
		desc := strings.ToLower(ai.Description)

		// Check scene exits first (cross-scene movement)
		for _, exit := range scene.Exits {
			dirMatch := strings.Contains(desc, strings.ToLower(exit.Direction))
			descMatch := false
			for _, word := range strings.Fields(strings.ToLower(exit.Description)) {
				if len(word) > 4 && strings.Contains(desc, word) {
					descMatch = true
					break
				}
			}
			if (dirMatch || descMatch) && exit.TargetSceneID != "" && !exit.Locked {
				oldSceneID := character.Position.SceneID
				oldZoneID := character.Position.ZoneID
				character.Position.SceneID = exit.TargetSceneID
				character.Position.ZoneID = ""
				_ = o.CharRepo.Update(ctx, character)
				events = append(events, domain.StateEvent{
					TurnID:    turnID,
					Type:      domain.StateSceneChanged,
					EntityID:  character.ID,
					Before:    map[string]any{"sceneId": oldSceneID, "zoneId": oldZoneID},
					After:     map[string]any{"sceneId": character.Position.SceneID, "zoneId": ""},
					CreatedAt: time.Now(),
				})
				log.Printf("deterministic movement: scene %s → %s via exit %q", oldSceneID, exit.TargetSceneID, exit.Direction)
				if o.ContractRepo != nil {
					_ = o.ContractRepo.ExpireByScene(ctx, character.CampaignID, oldSceneID)
				}
				return events
			}
		}

	}
	return events
}

func (o *Orchestrator) fallbackStubResponse(ctx context.Context, t *domain.Turn, messages []domain.GameMessage) (*domain.SubmitTurnResponse, error) {
	messages = append(messages, domain.GameMessage{
		TurnID: t.ID, Speaker: domain.SpeakerNarrator,
		Content:    "The world holds its breath... (No LLM provider available — set GOOGLE_API_KEY, ANTHROPIC_API_KEY, or OPENAI_API_KEY in .env)",
		Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
	})
	_ = o.MessageRepo.CreateMany(ctx, messages)
	return &domain.SubmitTurnResponse{
		TurnID: t.ID, Messages: messages,
		RollEvents: []domain.RollEvent{}, StateEvents: []domain.StateEvent{},
	}, nil
}

// applyAttackDamage rolls damage for a hit and applies HP loss to the
// intent's target entities, marking any at 0 HP defeated.
func (o *Orchestrator) applyAttackDamage(ctx context.Context, turnID string, scene *domain.Scene, parsedIntent *domain.ParsedIntent) (rolls []domain.RollEvent, events []domain.StateEvent, msgs []domain.GameMessage) {
	// TODO: read damage formula from equipped weapon + ability modifier
	damageFormula := "1d6+3"
	dmgRoll, dmgErr := dice.Roll(damageFormula, "damage")
	if dmgErr == nil {
		dmgRoll.TurnID = turnID
		rolls = append(rolls, *dmgRoll)
		_ = o.EventRepo.Append(ctx, turnID, domain.EventDiceRolled, dmgRoll)

		for _, ai := range parsedIntent.ActionIntents {
			for _, tid := range ai.TargetEntityIDs {
				if ent := findEntity(scene, tid); ent != nil && ent.HP != nil {
					oldHP := ent.HP.Current
					ent.HP.Current -= dmgRoll.Total
					if ent.HP.Current < 0 {
						ent.HP.Current = 0
					}
					dmgEvent := domain.StateEvent{
						TurnID:    turnID,
						Type:      domain.StateHPChanged,
						EntityID:  ent.ID,
						Before:    map[string]any{"hp": oldHP},
						After:     map[string]any{"hp": ent.HP.Current},
						CreatedAt: time.Now(),
					}
					events = append(events, dmgEvent)
					_ = o.EventRepo.AppendMany(ctx, turnID, []domain.StateEvent{dmgEvent})
					_ = o.EntityRepo.Update(ctx, ent)

					// Check for entity death
					if ent.HP.Current <= 0 {
						ent.Visible = false
						ent.Disposition = domain.DispositionDead
						_ = o.EntityRepo.Update(ctx, ent)
						msgs = append(msgs, domain.GameMessage{
							TurnID: turnID, Speaker: domain.SpeakerRules,
							Content:    fmt.Sprintf("%s has been defeated!", ent.Name),
							Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
						})
					}
				}
			}
		}
	}
	return rolls, events, msgs
}
