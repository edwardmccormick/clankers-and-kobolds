package combat

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/repository"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/dice"
)

type Service struct {
	EntityRepo repository.EntityRepo
	SceneRepo  repository.SceneRepo
	CharRepo   repository.CharacterRepo
	EventRepo  repository.EventRepo
}

func NewService(entityRepo repository.EntityRepo, sceneRepo repository.SceneRepo, charRepo repository.CharacterRepo, eventRepo repository.EventRepo) *Service {
	return &Service{EntityRepo: entityRepo, SceneRepo: sceneRepo, CharRepo: charRepo, EventRepo: eventRepo}
}

type EnemyAction struct {
	Entity  domain.Entity
	Action  string
	Roll    *domain.RollEvent
	Damage  int
	Hit     bool
	Message string
}

func (s *Service) ResolveEnemyTurns(ctx context.Context, turnID string, scene *domain.Scene, character *domain.PlayerCharacter) ([]EnemyAction, []domain.StateEvent, error) {
	var actions []EnemyAction
	var stateEvents []domain.StateEvent

	for i := range scene.Entities {
		ent := &scene.Entities[i]
		if ent.Disposition != domain.DispositionHostile || !ent.Visible {
			continue
		}
		if ent.HP != nil && ent.HP.Current <= 0 {
			continue
		}

		action := resolveEnemyAction(ent, character, scene)
		actions = append(actions, action)

		if action.Hit && action.Damage > 0 {
			oldHP := character.HP.Current
			character.HP.Current -= action.Damage
			if character.HP.Current < 0 {
				character.HP.Current = 0
			}

			stateEvents = append(stateEvents, domain.StateEvent{
				TurnID:   turnID,
				Type:     domain.StateHPChanged,
				EntityID: character.ID,
				Before:   map[string]any{"hp": oldHP},
				After:    map[string]any{"hp": character.HP.Current},
				CreatedAt: time.Now(),
			})
			_ = s.CharRepo.Update(ctx, character)
		}

		if action.Roll != nil {
			action.Roll.TurnID = turnID
			_ = s.EventRepo.Append(ctx, turnID, domain.EventDiceRolled, action.Roll)
		}
	}

	if len(stateEvents) > 0 {
		_ = s.EventRepo.AppendMany(ctx, turnID, stateEvents)
	}

	// Mark any entities that dropped to 0 HP as dead
	for i := range scene.Entities {
		ent := &scene.Entities[i]
		if ent.HP != nil && ent.HP.Current <= 0 && ent.Disposition != domain.DispositionDead {
			ent.Visible = false
			ent.Disposition = domain.DispositionDead
			_ = s.EntityRepo.Update(ctx, ent)
			actions = append(actions, EnemyAction{
				Entity:  *ent,
				Action:  "defeated",
				Message: fmt.Sprintf("%s has been defeated!", ent.Name),
			})
		}
	}

	if !scene.InCombat {
		scene.InCombat = hasHostileEntities(scene)
		if scene.InCombat {
			_ = s.SceneRepo.Update(ctx, scene)
		}
	}
	if scene.InCombat && !hasHostileEntities(scene) {
		scene.InCombat = false
		_ = s.SceneRepo.Update(ctx, scene)
	}

	return actions, stateEvents, nil
}

func resolveEnemyAction(ent *domain.Entity, character *domain.PlayerCharacter, scene *domain.Scene) EnemyAction {
	action := EnemyAction{Entity: *ent}

	if ent.Stats == nil {
		action.Action = "wait"
		action.Message = fmt.Sprintf("%s hesitates.", ent.Name)
		return action
	}

	bothGeneral := ent.CurrentZoneID == "" && character.Position.ZoneID == ""
	sameZone := ent.CurrentZoneID != "" && ent.CurrentZoneID == character.Position.ZoneID
	inMeleeRange := bothGeneral || sameZone
	adjacent := !inMeleeRange && isAdjacentZone(scene, ent.CurrentZoneID, character.Position.ZoneID)

	if !inMeleeRange && !adjacent {
		if ent.CurrentZoneID == "" && character.Position.ZoneID != "" {
			if prefersMelee(ent) {
				ent.CurrentZoneID = character.Position.ZoneID
				action.Action = "move"
				action.Message = fmt.Sprintf("%s closes to melee range.", ent.Name)
				return action
			}
		} else {
			action.Action = "move"
			targetZone := findClosestZoneToward(scene, ent.CurrentZoneID, character.Position.ZoneID)
			if targetZone != "" {
				ent.CurrentZoneID = targetZone
				action.Message = fmt.Sprintf("%s moves closer.", ent.Name)
			} else {
				action.Action = "wait"
				action.Message = fmt.Sprintf("%s cannot reach you.", ent.Name)
			}
			return action
		}
	}

	if !inMeleeRange && adjacent {
		if prefersMelee(ent) {
			ent.CurrentZoneID = character.Position.ZoneID
			action.Action = "move"
			action.Message = fmt.Sprintf("%s closes to melee range.", ent.Name)
			return action
		}
	}

	action.Action = "attack"
	attackRoll, err := dice.Roll("1d20", fmt.Sprintf("%s attacks %s", ent.Name, character.Name))
	if err != nil {
		log.Printf("enemy attack roll failed: %v", err)
		action.Action = "wait"
		action.Message = fmt.Sprintf("%s fumbles.", ent.Name)
		return action
	}

	total := attackRoll.Total + ent.Stats.AttackBonus
	attackRoll.Modifier = ent.Stats.AttackBonus
	attackRoll.Total = total
	action.Roll = attackRoll
	action.Hit = total >= character.ArmorClass

	if action.Hit {
		if ent.Stats.DamageFormula != "" {
			dmgRoll, err := dice.Roll(ent.Stats.DamageFormula, fmt.Sprintf("%s damage", ent.Name))
			if err == nil {
				action.Damage = dmgRoll.Total
			}
		}
		action.Message = fmt.Sprintf("%s attacks and hits for %d damage!", ent.Name, action.Damage)
	} else {
		action.Message = fmt.Sprintf("%s attacks but misses.", ent.Name)
	}

	return action
}

func hasHostileEntities(scene *domain.Scene) bool {
	for _, e := range scene.Entities {
		if e.Disposition == domain.DispositionHostile && e.Visible && (e.HP == nil || e.HP.Current > 0) {
			return true
		}
	}
	return false
}

func isAdjacentZone(scene *domain.Scene, zoneA, zoneB string) bool {
	for _, z := range scene.Zones {
		if z.ID == zoneA {
			for _, adj := range z.AdjacentZoneIDs {
				if adj == zoneB {
					return true
				}
			}
			return false
		}
	}
	return false
}

func findClosestZoneToward(scene *domain.Scene, fromZone, towardZone string) string {
	for _, z := range scene.Zones {
		if z.ID == fromZone {
			for _, adj := range z.AdjacentZoneIDs {
				if adj == towardZone {
					return adj
				}
			}
			if len(z.AdjacentZoneIDs) > 0 {
				return z.AdjacentZoneIDs[0]
			}
			return ""
		}
	}
	return ""
}

func prefersMelee(ent *domain.Entity) bool {
	if ent.Tactics == nil {
		return true
	}
	return ent.Tactics.PreferredRange == "" || ent.Tactics.PreferredRange == "melee"
}
