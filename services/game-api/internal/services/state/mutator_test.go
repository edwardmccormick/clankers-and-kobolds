package state

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestResolve_AutomaticSuccess(t *testing.T) {
	plan := &domain.AdjudicationPlan{
		Resolution: domain.ResolutionAutomaticSuccess,
	}
	outcome := Resolve(plan, nil, nil, nil, nil)
	if !outcome.Success {
		t.Error("automatic success should yield Success=true")
	}
}

func TestResolve_AutomaticFailure(t *testing.T) {
	plan := &domain.AdjudicationPlan{
		Resolution: domain.ResolutionAutomaticFailure,
	}
	outcome := Resolve(plan, nil, nil, nil, nil)
	if outcome.Success {
		t.Error("automatic failure should yield Success=false")
	}
}

func TestResolve_AbilityCheck_Success(t *testing.T) {
	plan := &domain.AdjudicationPlan{
		Resolution: domain.ResolutionAbilityCheck,
		Check:      &domain.CheckRequirement{Ability: "dexterity", Skill: "stealth", DC: 12},
	}
	nat15 := 15
	roll := &domain.RollEvent{Total: 15, Natural: &nat15, Modifier: 0, Formula: "1d20"}
	char := &domain.PlayerCharacter{
		Attributes: domain.Attributes{Dexterity: 16},
		Skills:     map[string]int{"stealth": 5},
	}

	outcome := Resolve(plan, roll, char, nil, nil)

	if !outcome.Success {
		t.Errorf("expected success: roll total after modifier = %d, DC = %d", roll.Total, plan.Check.DC)
	}
}

func TestResolve_AbilityCheck_Failure(t *testing.T) {
	plan := &domain.AdjudicationPlan{
		Resolution: domain.ResolutionAbilityCheck,
		Check:      &domain.CheckRequirement{Ability: "dexterity", Skill: "stealth", DC: 15},
	}
	nat5 := 5
	roll := &domain.RollEvent{Total: 5, Natural: &nat5, Modifier: 0, Formula: "1d20"}
	char := &domain.PlayerCharacter{
		Attributes: domain.Attributes{Dexterity: 16},
		Skills:     map[string]int{"stealth": 5},
	}

	outcome := Resolve(plan, roll, char, nil, nil)

	if outcome.Success {
		t.Errorf("expected failure: natural roll 5 + stealth 5 = 10, DC = 15")
	}
}

func TestResolve_ConversationOnly(t *testing.T) {
	plan := &domain.AdjudicationPlan{
		Resolution: domain.ResolutionConversationOnly,
	}
	outcome := Resolve(plan, nil, nil, nil, nil)
	if !outcome.Success {
		t.Error("conversation_only should yield Success=true")
	}
}

func TestGetAbilityModifier(t *testing.T) {
	char := &domain.PlayerCharacter{
		Attributes: domain.Attributes{
			Strength:     10,
			Dexterity:    16,
			Constitution: 14,
			Intelligence: 8,
			Wisdom:       12,
			Charisma:     15,
		},
	}

	tests := []struct {
		ability string
		expect  int
	}{
		{"strength", 0},
		{"dexterity", 3},
		{"constitution", 2},
		{"intelligence", -1},
		{"wisdom", 1},
		{"charisma", 2},
	}

	for _, tt := range tests {
		got := getAbilityModifier(char, tt.ability)
		if got != tt.expect {
			t.Errorf("getAbilityModifier(%s) = %d, want %d", tt.ability, got, tt.expect)
		}
	}
}
