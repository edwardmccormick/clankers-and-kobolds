package rules

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func testScene() *domain.Scene {
	return &domain.Scene{
		ID:    "scene_test_001",
		Title: "Test Scene",
		Zones: []domain.SceneZone{
			{ID: "zone_nave", Name: "Chapel Nave", AdjacentZoneIDs: []string{"zone_stairs"}},
			{ID: "zone_stairs", Name: "Crypt Stairs", AdjacentZoneIDs: []string{"zone_nave", "zone_reliquary"}},
			{ID: "zone_reliquary", Name: "Flooded Reliquary", AdjacentZoneIDs: []string{"zone_stairs"}},
		},
		Entities: []domain.Entity{
			{ID: "ent_goblin", Name: "Goblin", Kind: domain.EntityEnemy, Disposition: domain.DispositionHostile, CurrentZoneID: "zone_stairs", Visible: true, KnownToPlayer: true, HP: &domain.HitPoints{Current: 10, Max: 10}, Stats: &domain.MinimalStats{AC: 12, AttackBonus: 3, DamageFormula: "1d6+1"}},
			{ID: "ent_halven", Name: "Sister Halven", Kind: domain.EntityNPC, Disposition: domain.DispositionAfraid, CurrentZoneID: "zone_nave", Visible: true, KnownToPlayer: true},
		},
		Objects: []domain.SceneObject{
			{ID: "obj_door_unlocked", Name: "Wooden Door", CurrentZoneID: "zone_nave", Tags: []string{"door"}},
			{ID: "obj_door_locked", Name: "Iron Door", CurrentZoneID: "zone_reliquary", Tags: []string{"door", "locked"}},
		},
	}
}

func testCharacter(zoneID string) *domain.PlayerCharacter {
	return &domain.PlayerCharacter{
		ID:         "char_test_001",
		Name:       "Test Rogue",
		ClassName:  "Rogue",
		Level:      3,
		HP:         domain.HitPoints{Current: 22, Max: 22},
		ArmorClass: 15,
		Attributes: domain.Attributes{Strength: 10, Dexterity: 16, Constitution: 12, Intelligence: 14, Wisdom: 10, Charisma: 12},
		Skills:     map[string]int{"stealth": 5, "perception": 2, "athletics": 0},
		Position:   domain.CharacterPosition{SceneID: "scene_test_001", ZoneID: zoneID},
	}
}

func TestNoTeleporting_AttackEntityInDifferentZone(t *testing.T) {
	scene := testScene()
	scene.Entities[0].CurrentZoneID = "zone_reliquary"
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "attack", Description: "stab the goblin", TargetEntityIDs: []string{"ent_goblin"}},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAttackRoll,
		Check:          &domain.CheckRequirement{Ability: "dexterity", DC: 12},
	}

	result := Validate(scene, char, intent, plan)

	hasZoneError := false
	for _, e := range result.Errors {
		if e == "cannot melee attack Goblin — not in same or adjacent zone" {
			hasZoneError = true
		}
	}

	if !hasZoneError {
		t.Errorf("expected zone proximity error for attacking entity in non-adjacent zone, got errors: %v", result.Errors)
	}
}

func TestNoTeleporting_AttackEntityInAdjacentZone(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "attack", Description: "shoot the goblin", TargetEntityIDs: []string{"ent_goblin"}},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAttackRoll,
		Check:          &domain.CheckRequirement{Ability: "dexterity", DC: 12},
	}

	result := Validate(scene, char, intent, plan)

	for _, e := range result.Errors {
		if e == "cannot melee attack Goblin — not in same or adjacent zone" {
			t.Errorf("should allow attacking entity in adjacent zone, but got proximity error")
		}
	}
}

func TestDCRange_ClampsToValid(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "inspect", Description: "look around"},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAbilityCheck,
		Check:          &domain.CheckRequirement{Ability: "wisdom", Skill: "perception", DC: 50},
	}

	result := Validate(scene, char, intent, plan)

	if result.Adjusted.Check.DC > 30 {
		t.Errorf("DC should be clamped to 30, got %d", result.Adjusted.Check.DC)
	}
}

func TestDCRange_LowDCClamped(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "inspect", Description: "look around"},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAbilityCheck,
		Check:          &domain.CheckRequirement{Ability: "wisdom", DC: 2},
	}

	result := Validate(scene, char, intent, plan)

	if result.Adjusted.Check.DC < 5 {
		t.Errorf("DC should be clamped to minimum 5, got %d", result.Adjusted.Check.DC)
	}
}

func TestEntityPresenceValidation(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "talk", Description: "talk to the dragon", TargetEntityIDs: []string{"ent_nonexistent"}},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionConversationOnly,
	}

	result := Validate(scene, char, intent, plan)

	hasError := false
	for _, e := range result.Errors {
		if e == `target entity "ent_nonexistent" not found in scene` {
			hasError = true
		}
	}
	if !hasError {
		t.Errorf("expected entity not found error, got: %v", result.Errors)
	}
}

func TestValidSkill(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "sneak", Description: "sneak past"},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAbilityCheck,
		Check:          &domain.CheckRequirement{Ability: "dexterity", Skill: "stealth", DC: 12},
	}

	result := Validate(scene, char, intent, plan)

	if !result.Valid {
		t.Errorf("expected valid result for stealth check, got errors: %v", result.Errors)
	}
}

func TestObjectPresenceValidation(t *testing.T) {
	scene := testScene()
	char := testCharacter("zone_nave")

	intent := &domain.ParsedIntent{
		ActionIntents: []domain.ActionIntent{
			{Type: "use_object", Description: "use the lever", TargetObjectIDs: []string{"obj_nonexistent"}},
		},
	}

	plan := &domain.AdjudicationPlan{
		ActionPossible: true,
		Resolution:     domain.ResolutionAutomaticSuccess,
	}

	result := Validate(scene, char, intent, plan)

	hasError := false
	for _, e := range result.Errors {
		if e == `target object "obj_nonexistent" not found in scene` {
			hasError = true
		}
	}
	if !hasError {
		t.Errorf("expected object not found error, got: %v", result.Errors)
	}
}

func TestAllFiveESkillsAreValid(t *testing.T) {
	for _, skill := range []string{"arcana", "history", "religion", "nature", "insight", "medicine", "survival", "performance", "animal_handling", "acrobatics", "sleight_of_hand"} {
		plan := &domain.AdjudicationPlan{Check: &domain.CheckRequirement{Ability: "intelligence", Skill: skill, DC: 15}}
		res := Validate(&domain.Scene{}, &domain.PlayerCharacter{}, &domain.ParsedIntent{}, plan)
		if res.Adjusted.Check.Skill != skill {
			t.Errorf("%s was cleared: %v", skill, res.Errors)
		}
	}
}
