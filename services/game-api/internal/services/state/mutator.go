package state

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
)

type Outcome struct {
	Resolution domain.ResolutionType
	Success    bool
	Plan       *domain.AdjudicationPlan
	Roll       *domain.RollEvent
}

type Mutator struct {
	SceneRepo  repository.SceneRepo
	CharRepo   repository.CharacterRepo
	EntityRepo repository.EntityRepo
}

func NewMutator(sceneRepo repository.SceneRepo, charRepo repository.CharacterRepo, entityRepo repository.EntityRepo) *Mutator {
	return &Mutator{SceneRepo: sceneRepo, CharRepo: charRepo, EntityRepo: entityRepo}
}

func Resolve(plan *domain.AdjudicationPlan, roll *domain.RollEvent, character *domain.PlayerCharacter, scene *domain.Scene, intent *domain.ParsedIntent) *Outcome {
	outcome := &Outcome{
		Resolution: plan.Resolution,
		Plan:       plan,
		Roll:       roll,
	}

	switch plan.Resolution {
	case domain.ResolutionAutomaticSuccess, domain.ResolutionConversationOnly:
		outcome.Success = true
	case domain.ResolutionAutomaticFailure:
		outcome.Success = false
	case domain.ResolutionAbilityCheck, domain.ResolutionSavingThrow:
		if roll != nil && plan.Check != nil {
			if roll.Natural != nil && *roll.Natural == 1 {
				outcome.Success = false
				break
			}
			if roll.Natural != nil && *roll.Natural == 20 {
				outcome.Success = true
				break
			}
			modifier := getAbilityModifier(character, plan.Check.Ability)
			if plan.Check.Skill != "" {
				if bonus, ok := character.Skills[plan.Check.Skill]; ok {
					modifier = bonus
				}
			}
			total := roll.Total + modifier - roll.Modifier
			roll.Modifier = modifier
			roll.Total = total
			outcome.Success = total >= plan.Check.DC
		}
	case domain.ResolutionAttackRoll:
		if roll != nil {
			if roll.Natural != nil && *roll.Natural == 1 {
				outcome.Success = false
				break
			}
			if roll.Natural != nil && *roll.Natural == 20 {
				outcome.Success = true
				break
			}
			targetAC := 10
			if intent != nil && scene != nil {
				for _, ai := range intent.ActionIntents {
					for _, tid := range ai.TargetEntityIDs {
						if ent := findEntity(scene, tid); ent != nil && ent.Stats != nil {
							targetAC = ent.Stats.AC
						}
					}
				}
			}
			attackBonus := getAbilityModifier(character, "dexterity")
			strMod := getAbilityModifier(character, "strength")
			if strMod > attackBonus {
				attackBonus = strMod
			}
			roll.Modifier = attackBonus
			roll.Total = *roll.Natural + attackBonus
			outcome.Success = roll.Total >= targetAC
		}
	}

	return outcome
}

func (m *Mutator) Apply(ctx context.Context, turnID string, scene *domain.Scene, character *domain.PlayerCharacter, outcome *Outcome) ([]domain.StateEvent, error) {
	if !outcome.Success || outcome.Plan == nil {
		return nil, nil
	}

	var events []domain.StateEvent
	for _, change := range outcome.Plan.StateChanges {
		event := domain.StateEvent{
			TurnID:    turnID,
			Type:      domain.StateEventType(change.Type),
			EntityID:  change.TargetID,
			Before:    map[string]any{change.Field: change.OldValue},
			After:     map[string]any{change.Field: change.NewValue},
			CreatedAt: time.Now(),
		}

		switch change.Type {
		case "entity_moved":
			if ent := findEntity(scene, change.TargetID); ent != nil {
				if newZone, ok := change.NewValue.(string); ok {
					resolved := resolveZone(scene, newZone)
					if resolved != "" {
						event.Before = map[string]any{"zoneId": ent.CurrentZoneID}
						ent.CurrentZoneID = resolved
						event.After = map[string]any{"zoneId": resolved}
						_ = m.EntityRepo.Update(ctx, ent)
					}
				}
			} else if change.TargetID == character.ID || change.TargetID == "player" {
				if newZone, ok := change.NewValue.(string); ok {
					resolved := resolveZone(scene, newZone)
					if resolved != "" {
						event.Before = map[string]any{"zoneId": character.Position.ZoneID}
						character.Position.ZoneID = resolved
						event.After = map[string]any{"zoneId": resolved}
						_ = m.CharRepo.Update(ctx, character)
					}
					// If zone doesn't resolve, skip — the deterministic fallback handles it
				}
			}

		case "hp_changed":
			if ent := findEntity(scene, change.TargetID); ent != nil && ent.HP != nil {
				event.Before = map[string]any{"hp": ent.HP.Current}
				if delta, ok := toInt(change.NewValue); ok {
					ent.HP.Current += delta
					if ent.HP.Current < 0 {
						ent.HP.Current = 0
					}
					if ent.HP.Current > ent.HP.Max {
						ent.HP.Current = ent.HP.Max
					}
					event.After = map[string]any{"hp": ent.HP.Current}
					_ = m.EntityRepo.Update(ctx, ent)
				}
			}

		case "npc_disposition_changed":
			if ent := findEntity(scene, change.TargetID); ent != nil {
				event.Before = map[string]any{"disposition": string(ent.Disposition)}
				if newDisp, ok := change.NewValue.(string); ok {
					ent.Disposition = domain.Disposition(newDisp)
					event.After = map[string]any{"disposition": newDisp}
					_ = m.EntityRepo.Update(ctx, ent)
				}
			}

		case "clock_advanced":
			for i := range scene.Clocks {
				if scene.Clocks[i].ID == change.TargetID {
					event.Before = map[string]any{"current": scene.Clocks[i].Current}
					scene.Clocks[i].Current++
					if scene.Clocks[i].Current > scene.Clocks[i].Max {
						scene.Clocks[i].Current = scene.Clocks[i].Max
					}
					event.After = map[string]any{"current": scene.Clocks[i].Current}
					_ = m.SceneRepo.Update(ctx, scene)
					break
				}
			}

		case "entity_departed":
			if ent := findEntity(scene, change.TargetID); ent != nil {
				event.Before = map[string]any{"visible": ent.Visible, "disposition": string(ent.Disposition)}
				ent.Visible = false
				event.After = map[string]any{"visible": false, "disposition": string(ent.Disposition)}
				_ = m.EntityRepo.Update(ctx, ent)
			}

		case "condition_added", "condition_removed":
			name, _ := change.NewValue.(string)
			if name == "" {
				break
			}
			add := change.Type == "condition_added"
			if ent := findEntity(scene, change.TargetID); ent != nil {
				before := conditionNames(ent.Conditions)
				if next, changed := setCondition(ent.Conditions, name, add); changed {
					ent.Conditions = next
					event.Before = map[string]any{"conditions": before}
					event.After = map[string]any{"conditions": conditionNames(next)}
					_ = m.EntityRepo.Update(ctx, ent)
				} else {
					event.After = nil
				}
			} else if change.TargetID == character.ID || change.TargetID == "player" {
				before := conditionNames(character.Conditions)
				if next, changed := setCondition(character.Conditions, name, add); changed {
					character.Conditions = next
					event.EntityID = character.ID
					event.Before = map[string]any{"conditions": before}
					event.After = map[string]any{"conditions": conditionNames(next)}
					_ = m.CharRepo.Update(ctx, character)
				} else {
					event.After = nil
				}
			} else {
				event.After = nil
			}

		case "zone_created":
			// NewValue is the zone name, or {"name": ..., "tags": [...]}
			// from the decision-engine adjudicator.
			var tags []string
			if nv, ok := change.NewValue.(map[string]any); ok {
				change.NewValue, _ = nv["name"].(string)
				switch t := nv["tags"].(type) {
				case []string:
					tags = t
				case []any:
					for _, x := range t {
						if s, ok := x.(string); ok {
							tags = append(tags, s)
						}
					}
				}
			}
			if name, ok := change.NewValue.(string); ok && name != "" {
				zoneID := fmt.Sprintf("zone_dynamic_%d", time.Now().UnixNano())
				desc := change.Description
				if desc == "" {
					desc = fmt.Sprintf("Dynamic position: %s", name)
				}
				var adjIDs []string
				if change.Field != "" {
					adjIDs = []string{change.Field}
				}
				newZone := domain.SceneZone{
					ID:              zoneID,
					SceneID:         scene.ID,
					Name:            name,
					Description:     desc,
					AdjacentZoneIDs: adjIDs,
					Tags:            tags,
				}
				// Adjacency is read from either side, so link both ways.
				for i := range scene.Zones {
					if scene.Zones[i].ID == change.Field {
						scene.Zones[i].AdjacentZoneIDs = append(scene.Zones[i].AdjacentZoneIDs, zoneID)
					}
				}
				scene.Zones = append(scene.Zones, newZone)
				event.After = map[string]any{"zoneId": zoneID, "name": name}
				if err := m.SceneRepo.Update(ctx, scene); err != nil {
					log.Printf("saving new zone %q failed: %v", name, err)
				}
			}

		case "zone_assigned":
			if zoneVal, ok := change.NewValue.(string); ok {
				resolved := resolveZone(scene, zoneVal)
				if resolved == "" {
					resolved = zoneVal
				}
				if change.TargetID == character.ID || change.TargetID == "player" {
					event.Before = map[string]any{"zoneId": character.Position.ZoneID}
					character.Position.ZoneID = resolved
					event.After = map[string]any{"zoneId": resolved}
					_ = m.CharRepo.Update(ctx, character)
				} else if ent := findEntity(scene, change.TargetID); ent != nil {
					event.Before = map[string]any{"zoneId": ent.CurrentZoneID}
					ent.CurrentZoneID = resolved
					event.After = map[string]any{"zoneId": resolved}
					_ = m.EntityRepo.Update(ctx, ent)
				}
			}

		case "scene_changed":
			if newSceneID, ok := change.NewValue.(string); ok {
				resolvedID := newSceneID
				if _, err := m.SceneRepo.Get(ctx, resolvedID); err != nil {
					resolvedID = resolveSceneFromExits(scene, newSceneID)
				}
				// No event when the player doesn't actually leave: callers
				// treat scene_changed as proof they did.
				if resolvedID == "" {
					event.After = nil
					break
				}
				if _, err := m.SceneRepo.Get(ctx, resolvedID); err != nil {
					event.After = nil
					break
				}
				event.Before = map[string]any{"sceneId": character.Position.SceneID, "zoneId": character.Position.ZoneID}
				character.Position.SceneID = resolvedID
				character.Position.ZoneID = ""
				event.After = map[string]any{"sceneId": character.Position.SceneID, "zoneId": ""}
				_ = m.CharRepo.Update(ctx, character)
			}
		}

		if event.After != nil {
			events = append(events, event)
		}
	}

	return events, nil
}

func findEntity(scene *domain.Scene, id string) *domain.Entity {
	for i := range scene.Entities {
		if scene.Entities[i].ID == id {
			return &scene.Entities[i]
		}
	}
	return nil
}

func resolveZone(scene *domain.Scene, value string) string {
	for _, z := range scene.Zones {
		if z.ID == value {
			return value
		}
	}
	// Exact name beats fuzzy, newest first: "Behind The Altar" must not land
	// in an older "Altar".
	for i := len(scene.Zones) - 1; i >= 0; i-- {
		if strings.EqualFold(scene.Zones[i].Name, value) {
			return scene.Zones[i].ID
		}
	}
	lower := strings.ToLower(value)
	for _, z := range scene.Zones {
		if strings.Contains(lower, strings.ToLower(z.Name)) ||
			strings.Contains(strings.ToLower(z.Name), lower) {
			return z.ID
		}
	}
	return ""
}

func resolveSceneFromExits(scene *domain.Scene, llmValue string) string {
	lower := strings.ToLower(strings.TrimSpace(llmValue))
	if lower == "" {
		return "" // would fuzzy-match every exit
	}
	for _, exit := range scene.Exits {
		if exit.TargetSceneID == "" {
			continue
		}
		if strings.Contains(strings.ToLower(exit.Description), lower) ||
			strings.Contains(strings.ToLower(exit.Direction), lower) ||
			strings.Contains(lower, strings.ToLower(exit.Direction)) ||
			strings.Contains(strings.ToLower(exit.TargetSceneID), lower) {
			return exit.TargetSceneID
		}
	}
	return ""
}

func getAbilityModifier(c *domain.PlayerCharacter, ability string) int {
	var score int
	switch ability {
	case "strength":
		score = c.Attributes.Strength
	case "dexterity":
		score = c.Attributes.Dexterity
	case "constitution":
		score = c.Attributes.Constitution
	case "intelligence":
		score = c.Attributes.Intelligence
	case "wisdom":
		score = c.Attributes.Wisdom
	case "charisma":
		score = c.Attributes.Charisma
	}
	return (score - 10) / 2
}

func toInt(v any) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case float64:
		return int(val), true
	case string:
		var n int
		_, err := fmt.Sscanf(val, "%d", &n)
		return n, err == nil
	}
	return 0, false
}

func conditionNames(cs []domain.Condition) []string {
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.Name
	}
	return names
}

// setCondition adds or removes a named condition, reporting whether anything
// changed. Adding an existing condition is a no-op.
func setCondition(cs []domain.Condition, name string, add bool) ([]domain.Condition, bool) {
	for i, c := range cs {
		if strings.EqualFold(c.Name, name) {
			if add {
				return cs, false
			}
			return append(append([]domain.Condition{}, cs[:i]...), cs[i+1:]...), true
		}
	}
	if !add {
		return cs, false
	}
	return append(append([]domain.Condition{}, cs...), domain.Condition{Name: name}), true
}
