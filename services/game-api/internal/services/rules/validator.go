package rules

import (
	"fmt"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ValidationResult struct {
	Valid    bool
	Errors  []string
	Adjusted *domain.AdjudicationPlan
}

func Validate(scene *domain.Scene, character *domain.PlayerCharacter, intent *domain.ParsedIntent, plan *domain.AdjudicationPlan) *ValidationResult {
	result := &ValidationResult{Valid: true, Adjusted: plan}
	var errors []string

	for _, action := range intent.ActionIntents {
		for _, targetID := range action.TargetEntityIDs {
			if !entityInScene(scene, targetID) {
				errors = append(errors, fmt.Sprintf("target entity %q not found in scene", targetID))
			}
		}
		for _, targetID := range action.TargetObjectIDs {
			if !objectInScene(scene, targetID) {
				errors = append(errors, fmt.Sprintf("target object %q not found in scene", targetID))
			}
		}

		if action.Type == "attack" {
			for _, targetID := range action.TargetEntityIDs {
				ent := findEntity(scene, targetID)
				if ent == nil {
					continue
				}
				bothGeneral := ent.CurrentZoneID == "" && character.Position.ZoneID == ""
				sameZone := ent.CurrentZoneID != "" && ent.CurrentZoneID == character.Position.ZoneID
				if !bothGeneral && !sameZone && !zonesAdjacent(scene, character.Position.ZoneID, ent.CurrentZoneID) {
					errors = append(errors, fmt.Sprintf("cannot melee attack %s — not in same or adjacent zone", ent.Name))
				}
			}
		}
	}

	if plan.Check != nil {
		if plan.Check.DC < 5 || plan.Check.DC > 30 {
			plan.Check.DC = clamp(plan.Check.DC, 5, 30)
			errors = append(errors, fmt.Sprintf("DC clamped to valid range: %d", plan.Check.DC))
		}

		validSkills := map[string]bool{
			"athletics": true, "stealth": true, "perception": true, "investigation": true,
			"persuasion": true, "deception": true, "intimidation": true, "lore": true,
		}
		if plan.Check.Skill != "" && !validSkills[plan.Check.Skill] {
			errors = append(errors, fmt.Sprintf("invalid skill %q, clearing", plan.Check.Skill))
			plan.Check.Skill = ""
		}

		validAbilities := map[string]bool{
			"strength": true, "dexterity": true, "constitution": true,
			"intelligence": true, "wisdom": true, "charisma": true,
		}
		if !validAbilities[plan.Check.Ability] {
			errors = append(errors, fmt.Sprintf("invalid ability %q", plan.Check.Ability))
			result.Valid = false
		}
	}

	if len(errors) > 0 {
		result.Errors = errors
	}

	return result
}

func entityInScene(scene *domain.Scene, id string) bool {
	return findEntity(scene, id) != nil
}

func findEntity(scene *domain.Scene, id string) *domain.Entity {
	for i := range scene.Entities {
		if scene.Entities[i].ID == id {
			return &scene.Entities[i]
		}
	}
	return nil
}

func objectInScene(scene *domain.Scene, id string) bool {
	for _, o := range scene.Objects {
		if o.ID == id {
			return true
		}
	}
	return false
}

func zonesAdjacent(scene *domain.Scene, zoneA, zoneB string) bool {
	for _, z := range scene.Zones {
		if z.ID == zoneA {
			for _, adj := range z.AdjacentZoneIDs {
				if adj == zoneB {
					return true
				}
			}
		}
	}
	return false
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
