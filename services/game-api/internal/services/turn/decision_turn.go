package turn

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/decision/adjudicate"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/dice"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/rules"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

// Event types for the decision engine. Every Jev exchange is recorded so
// turns can be replayed (decision.ReplayClient) without network calls.
const (
	EventDecisionRequested domain.GameEventType = "decision_requested"
	EventDecisionAnswered  domain.GameEventType = "decision_answered"
	EventDecisionMade      domain.GameEventType = "decision_made"
	EventClarifyRequested  domain.GameEventType = "clarification_requested"
)

const fallbackZoneName = "New Vantage Point"

// submitDecisionTurn runs a turn through the decision engine:
// Jev pass 1 → clarify? → pass 2 → clarify? → Go adjudication → each step
// through validate/roll/resolve/mutate → narrate once.
func (o *Orchestrator) submitDecisionTurn(ctx context.Context, t *domain.Turn, tc *TurnContext, activeContracts []domain.DMContract, allMessages []domain.GameMessage) (*domain.SubmitTurnResponse, error) {
	scene, character, req := tc.Scene, tc.Character, tc.Request
	var allRollEvents []domain.RollEvent
	var allStateEvents []domain.StateEvent

	in := decision.TurnInput{
		Scene: scene, Character: character,
		SceneSummary: tc.SceneSummary(), EntityList: tc.EntityList(), ObjectList: tc.ObjectList(),
		CharacterSummary: tc.CharacterSummary(), RecentHistory: tc.RecentHistory(),
		Say: req.Say, Do: req.Do,
	}

	// 3. Decide (Jev, two passes; gated on pass-1 confidence).
	var clar *adjudicate.Clarification
	gate := func(ts decision.TurnStructure) bool {
		clar = o.DecisionPolicy.AfterPass1(ts, scene)
		return clar == nil
	}
	start := time.Now()
	dec, exchanges, err := o.Decider.Decide(ctx, in, gate)
	o.recordExchanges(ctx, t.ID, exchanges)
	if err != nil {
		log.Printf("decision failed: %v", err)
		return o.errorResponse(ctx, t, allMessages, fmt.Sprintf("Decision failed: %v", err))
	}
	_ = o.EventRepo.Append(ctx, t.ID, EventDecisionMade, dec)
	decJSON, _ := json.Marshal(dec)
	allMessages = append(allMessages, debugMsg(t.ID, fmt.Sprintf("[decision:%s %s] %dms %s", dec.Source, dec.Model, time.Since(start).Milliseconds(), decJSON)))

	// 4. Clarify if the player's intent is uncertain.
	if clar == nil && !dec.Partial {
		clar = o.DecisionPolicy.AfterPass2(dec, scene)
	}
	if clar != nil {
		return o.clarify(ctx, t, tc, clar, allMessages)
	}

	// 5. Adjudicate (deterministic).
	res := adjudicate.Adjudicate(dec, scene, character, activeContracts)

	if len(res.Upkeep) > 0 {
		evs, _ := o.Mutator.Apply(ctx, t.ID, scene, character, &state.Outcome{Success: true, Plan: &domain.AdjudicationPlan{StateChanges: res.Upkeep}})
		allStateEvents = append(allStateEvents, evs...)
		_ = o.EventRepo.AppendMany(ctx, t.ID, evs)
	}

	// 6–9. Resolve each step.
	var primary *state.Outcome
	var stepResults, guidance []string
	skipped := false // some step was not resolved
	for i := range res.Steps {
		st := &res.Steps[i]

		// An earlier step this turn may have killed the target.
		if name := deadTarget(scene, st); name != "" {
			stepResults = append(stepResults, fmt.Sprintf("%s: not resolved (%s is already dead)", stepLabel(scene, st), name))
			skipped = true
			continue
		}

		if st.NeedsZoneName {
			name := fallbackZoneName
			if o.Narrator != nil {
				if n, err := o.Narrator.NameZone(ctx, tc.SceneSummary(), req.Say, req.Do); err == nil {
					name = n
				} else {
					log.Printf("zone naming failed, using fallback: %v", err)
				}
			}
			adjudicate.SetZoneName(st, name)
		}

		if !st.Plan.ActionPossible {
			outcome := &state.Outcome{Resolution: st.Plan.Resolution, Success: false, Plan: st.Plan}
			allMessages = append(allMessages, domain.GameMessage{
				TurnID: t.ID, Speaker: domain.SpeakerRules, SpeakerName: "Rules",
				Content: st.Plan.ReasonIfImpossible, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
			})
			stepResults = append(stepResults, fmt.Sprintf("%s %s: impossible (%s)", st.Name, st.Action, st.Plan.ReasonIfImpossible))
			if primary == nil || st.Name == decision.StepMain {
				primary = outcome
			}
			continue
		}

		validation := rules.Validate(scene, character, st.Intent, st.Plan)
		if len(validation.Errors) > 0 {
			allMessages = append(allMessages, debugMsg(t.ID, fmt.Sprintf("Validation (%s): %v", st.Name, validation.Errors)))
		}
		st.Plan = validation.Adjusted
		_ = o.EventRepo.Append(ctx, t.ID, domain.EventAdjudicationPlanned, map[string]any{"step": st.Name, "plan": st.Plan, "intent": st.Intent})
		planJSON, _ := json.Marshal(st.Plan)
		allMessages = append(allMessages, debugMsg(t.ID, fmt.Sprintf("[go-adjudicator] %s/%s: %s", st.Name, st.Action, planJSON)))

		var roll *domain.RollEvent
		if st.Plan.RequiresRoll() {
			r, err := dice.Roll(st.Plan.RollFormula(), rollPurpose(scene, st))
			if err != nil {
				return nil, fmt.Errorf("dice roll failed: %w", err)
			}
			r.TurnID = t.ID
			roll = r
		}

		outcome := state.Resolve(st.Plan, roll, character, scene, st.Intent)
		if roll != nil {
			allRollEvents = append(allRollEvents, *roll)
			_ = o.EventRepo.Append(ctx, t.ID, domain.EventDiceRolled, roll)
			verdict := "Failure."
			if outcome.Success {
				verdict = "Success."
				if st.Plan.Resolution == domain.ResolutionAttackRoll {
					verdict = "Hit!"
				}
			} else if st.Plan.Resolution == domain.ResolutionAttackRoll {
				verdict = "Miss."
			}
			allMessages = append(allMessages, domain.GameMessage{
				TurnID: t.ID, Speaker: domain.SpeakerDice,
				Content:    fmt.Sprintf("%s: %s = %d. %s", roll.Purpose, roll.Formula, roll.Total, verdict),
				Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
			})
		}

		stateEvents, err := o.Mutator.Apply(ctx, t.ID, scene, character, outcome)
		if err != nil {
			log.Printf("state mutation failed (%s): %v", st.Name, err)
		}
		allStateEvents = append(allStateEvents, stateEvents...)
		_ = o.EventRepo.AppendMany(ctx, t.ID, stateEvents)
		if st.ViaExit && !sceneChanged(stateEvents) {
			// The destination couldn't be loaded: the player is still here.
			outcome.Success = false
			allMessages = append(allMessages, domain.GameMessage{
				TurnID: t.ID, Speaker: domain.SpeakerRules, SpeakerName: "Rules",
				Content: "You can't go that way right now.", Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
			})
		}

		if st.Plan.Resolution == domain.ResolutionAttackRoll && outcome.Success {
			dmgRolls, dmgEvents, dmgMsgs := o.applyAttackDamage(ctx, t.ID, scene, st.Intent)
			allRollEvents = append(allRollEvents, dmgRolls...)
			allStateEvents = append(allStateEvents, dmgEvents...)
			allMessages = append(allMessages, dmgMsgs...)
			for _, dr := range dmgRolls {
				allMessages = append(allMessages, domain.GameMessage{
					TurnID: t.ID, Speaker: domain.SpeakerDice,
					Content:    fmt.Sprintf("damage: %s = %d", dr.Formula, dr.Total),
					Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
				})
			}
		}

		stepResults = append(stepResults, describeResult(scene, st, outcome))
		if !outcome.Success && isInvestigation(st.Action) {
			guidance = append(guidance, fmt.Sprintf("The %s failed forward: if it would reveal a clue the adventure needs, reveal it at a cost or incompletely. Never say the player finds nothing when a critical clue is here. Otherwise it turns up nothing new.", stepLabel(scene, st)))
		}
		if st.Passive {
			guidance = append(guidance, fmt.Sprintf("The %s is passive: describe only what is obvious, reveal nothing hidden.", st.Name))
		}
		if primary == nil || st.Name == decision.StepMain || st.UsesMainAction {
			primary = outcome
		}

		if sceneChanged(stateEvents) {
			if o.ContractRepo != nil {
				_ = o.ContractRepo.ExpireByScene(ctx, character.CampaignID, scene.ID)
			}
			// The player left. Anything still queued did not happen here;
			// say so explicitly so the narrator doesn't invent outcomes.
			for _, rest := range res.Steps[i+1:] {
				stepResults = append(stepResults, fmt.Sprintf("%s: not resolved (the player left the scene first)", stepLabel(scene, &rest)))
			}
			skipped = skipped || i+1 < len(res.Steps)
			break
		}
	}

	if skipped {
		guidance = append(guidance, "Steps marked 'not resolved' did not happen. Do not narrate them.")
	}
	if primary == nil {
		primary = &state.Outcome{Resolution: domain.ResolutionConversationOnly, Success: true,
			Plan: &domain.AdjudicationPlan{ActionPossible: true, Resolution: domain.ResolutionConversationOnly}}
	}
	if decision.InCombat(scene) && dec.Structure.Talking.Yes {
		guidance = append(guidance, "Combat is underway: the player's in-world speech is brief, a sentence or two at most. Summarize anything longer.")
	}

	// 10. Narrate once, over every step.
	var narOutput *domain.NarrationOutput
	if o.Narrator != nil {
		out, narModel, err := o.Narrator.RenderTurn(ctx, tc.SceneSummary(), tc.EntityList(), tc.CharacterSummary(),
			req.Say, req.Do, primary, allStateEvents, "balanced", stepResults, guidance)
		if err != nil {
			log.Printf("narration failed: %v", err)
			allMessages = append(allMessages, narratorMsg(t.ID, "The moment passes... (an error occurred — check the debug message above)"))
		} else {
			for i := range out.Messages {
				out.Messages[i].TurnID = t.ID
				out.Messages[i].CreatedAt = time.Now()
			}
			allMessages = append(allMessages, out.Messages...)
			_ = o.EventRepo.Append(ctx, t.ID, domain.EventNarrationGenerated, map[string]any{"narration": out, "model": narModel})
			narOutput = out
		}
	} else {
		allMessages = append(allMessages, narratorMsg(t.ID, strings.Join(stepResults, " ")))
	}

	return o.completeTurn(ctx, t, tc, activeContracts, primary, narOutput, allMessages, allRollEvents, allStateEvents)
}

func (o *Orchestrator) clarify(ctx context.Context, t *domain.Turn, tc *TurnContext, clar *adjudicate.Clarification, allMessages []domain.GameMessage) (*domain.SubmitTurnResponse, error) {
	question := clar.Question
	source := "template"
	if clar.UseLLM && o.Narrator != nil {
		if q, err := o.Narrator.Clarify(ctx, tc.SceneSummary(), tc.EntityList(), tc.Request.Say, tc.Request.Do, clar.Reasons); err == nil {
			question, source = q, "narrator"
		} else {
			log.Printf("clarification LLM failed, using template: %v", err)
		}
	}
	_ = o.EventRepo.Append(ctx, t.ID, EventClarifyRequested, map[string]any{"question": question, "source": source, "reasons": clar.Reasons})
	allMessages = append(allMessages,
		debugMsg(t.ID, fmt.Sprintf("Clarification (%s): %s", source, strings.Join(clar.Reasons, "; "))),
		domain.GameMessage{
			TurnID: t.ID, Speaker: domain.SpeakerDM, SpeakerName: "Dungeon Master",
			Content: question, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now(),
		})
	_ = o.MessageRepo.CreateMany(ctx, allMessages)
	return &domain.SubmitTurnResponse{
		TurnID: t.ID, Messages: allMessages,
		RollEvents: []domain.RollEvent{}, StateEvents: []domain.StateEvent{},
	}, nil
}

func (o *Orchestrator) recordExchanges(ctx context.Context, turnID string, exchanges []decision.Exchange) {
	for _, ex := range exchanges {
		_ = o.EventRepo.Append(ctx, turnID, EventDecisionRequested, ex.Request)
		_ = o.EventRepo.Append(ctx, turnID, EventDecisionAnswered, map[string]any{
			"response": ex.Response, "latencyMs": ex.LatencyMS, "error": ex.Error,
		})
	}
}

func rollPurpose(scene *domain.Scene, st *adjudicate.Step) string {
	target := ""
	if ai := st.Intent.ActionIntents; len(ai) > 0 && len(ai[0].TargetEntityIDs) > 0 {
		if ent := findEntity(scene, ai[0].TargetEntityIDs[0]); ent != nil {
			target = ent.Name
		}
	}
	if st.Plan.Resolution == domain.ResolutionAttackRoll {
		if target == "" {
			target = "target"
		}
		return "attack roll vs " + target
	}
	if c := st.Plan.Check; c != nil {
		label := c.Ability
		if c.Skill != "" {
			label = c.Skill
		}
		return fmt.Sprintf("%s check (DC %d)", strings.ReplaceAll(label, "_", " "), c.DC)
	}
	return "roll"
}

func describeResult(scene *domain.Scene, st *adjudicate.Step, out *state.Outcome) string {
	verdict := "failure"
	if out.Success {
		verdict = "success"
	}
	s := fmt.Sprintf("%s: %s via %s", stepLabel(scene, st), verdict, st.Plan.Resolution)
	// Attack plans carry no DC (the roll is against the target's AC).
	if out.Roll != nil && st.Plan.Check != nil && st.Plan.Resolution != domain.ResolutionAttackRoll {
		s += fmt.Sprintf(" (rolled %d vs DC %d)", out.Roll.Total, st.Plan.Check.DC)
	}
	return s
}

// deadTarget names the step's target if it is a dead creature. Looking at or
// studying a body is still fine.
func deadTarget(scene *domain.Scene, st *adjudicate.Step) string {
	if isInvestigation(st.Action) {
		return ""
	}
	var ids []string
	for _, ai := range st.Intent.ActionIntents {
		ids = append(ids, ai.TargetEntityIDs...)
	}
	for _, sa := range st.Intent.SpeechActs {
		ids = append(ids, sa.TargetEntityID)
	}
	for _, id := range ids {
		if e := findEntity(scene, id); e != nil && e.Disposition == domain.DispositionDead {
			return e.Name
		}
	}
	return ""
}

func isInvestigation(action string) bool {
	switch action {
	case decision.ActSearch, decision.ActStudy, "look", "recall":
		return true
	}
	return false
}

// stepLabel names a step and its target, e.g. "main attack targeting Kobold".
func stepLabel(scene *domain.Scene, st *adjudicate.Step) string {
	target := ""
	if ai := st.Intent.ActionIntents; len(ai) > 0 {
		if ids := ai[0].TargetEntityIDs; len(ids) > 0 {
			if e := findEntity(scene, ids[0]); e != nil {
				target = " targeting " + e.Name
			}
		}
		if ids := ai[0].TargetObjectIDs; len(ids) > 0 {
			target = " targeting " + ids[0]
		}
	}
	if sa := st.Intent.SpeechActs; len(sa) > 0 && sa[0].TargetEntityID != "" {
		if e := findEntity(scene, sa[0].TargetEntityID); e != nil {
			target = " to " + e.Name
		}
	}
	label := string(st.Name)
	if st.Action != label {
		label += " " + st.Action
	}
	return label + target
}

func sceneChanged(evs []domain.StateEvent) bool {
	for _, e := range evs {
		if e.Type == domain.StateSceneChanged {
			return true
		}
	}
	return false
}

func debugMsg(turnID, content string) domain.GameMessage {
	return domain.GameMessage{TurnID: turnID, Speaker: domain.SpeakerDebug, Content: content, Visibility: domain.VisibilityGMDebug, CreatedAt: time.Now()}
}

func narratorMsg(turnID, content string) domain.GameMessage {
	return domain.GameMessage{TurnID: turnID, Speaker: domain.SpeakerNarrator, Content: content, Visibility: domain.VisibilityPlayer, CreatedAt: time.Now()}
}
