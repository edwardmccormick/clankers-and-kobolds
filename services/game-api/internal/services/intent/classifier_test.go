package intent

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestValidateIntentResult_ValidInput(t *testing.T) {
	dndAction := domain.DNDActionAttack
	result := &domain.IntentResult{
		InputMode:       domain.InputAct,
		TurnTerminating: true,
		InWorld:         true,
		BasicAction:     domain.BasicActionAttack,
		DNDAction:       &dndAction,
		Confidence:      0.95,
	}
	validateIntentResult(result)

	if result.BasicAction != domain.BasicActionAttack {
		t.Errorf("expected attack, got %s", result.BasicAction)
	}
	if *result.DNDAction != domain.DNDActionAttack {
		t.Errorf("expected attack DND action, got %s", *result.DNDAction)
	}
}

func TestValidateIntentResult_InvalidBasicAction(t *testing.T) {
	result := &domain.IntentResult{
		InputMode:   domain.InputAct,
		BasicAction: "emotionally_probe",
	}
	validateIntentResult(result)

	if result.BasicAction != domain.BasicActionNone {
		t.Errorf("expected none for invalid action, got %s", result.BasicAction)
	}
}

func TestValidateIntentResult_InvalidDNDAction(t *testing.T) {
	invalid := domain.DNDAction("fly_away")
	result := &domain.IntentResult{
		InputMode:   domain.InputAct,
		BasicAction: domain.BasicActionAttack,
		DNDAction:   &invalid,
	}
	validateIntentResult(result)

	if *result.DNDAction != domain.DNDActionImprovise {
		t.Errorf("expected improvise for invalid DND action, got %s", *result.DNDAction)
	}
}

func TestValidateIntentResult_AskDMNotTurnTerminating(t *testing.T) {
	result := &domain.IntentResult{
		InputMode:       domain.InputAskDM,
		TurnTerminating: true,
		BasicAction:     domain.BasicActionAskDM,
	}
	validateIntentResult(result)

	if result.TurnTerminating {
		t.Error("ask_dm should never be turn-terminating")
	}
}

func TestValidateIntentResult_InvalidAbilityNullsCheck(t *testing.T) {
	result := &domain.IntentResult{
		InputMode:   domain.InputAct,
		BasicAction: domain.BasicActionInspect,
		ProposedCheck: &domain.ProposedCheck{
			Ability:    "empathy",
			Skill:      "investigation",
			Difficulty: "hard",
		},
	}
	validateIntentResult(result)

	if result.ProposedCheck != nil {
		t.Error("expected proposed check to be nulled for invalid ability")
	}
}

func TestValidateIntentResult_InvalidSkillCleared(t *testing.T) {
	result := &domain.IntentResult{
		InputMode:   domain.InputAct,
		BasicAction: domain.BasicActionInspect,
		ProposedCheck: &domain.ProposedCheck{
			Ability:    "intelligence",
			Skill:      "hacking",
			Difficulty: "hard",
		},
	}
	validateIntentResult(result)

	if result.ProposedCheck.Skill != "" {
		t.Errorf("expected invalid skill to be cleared, got %s", result.ProposedCheck.Skill)
	}
}

func TestValidateIntentResult_InvalidInputMode(t *testing.T) {
	result := &domain.IntentResult{
		InputMode:   "yell",
		BasicAction: domain.BasicActionTalk,
	}
	validateIntentResult(result)

	if result.InputMode != domain.InputAct {
		t.Errorf("expected act for invalid input mode, got %s", result.InputMode)
	}
}

func TestIsValidEnums(t *testing.T) {
	if !domain.IsValidBasicAction(domain.BasicActionAttack) {
		t.Error("attack should be valid")
	}
	if domain.IsValidBasicAction("fly") {
		t.Error("fly should not be valid")
	}
	if !domain.IsValidDNDAction(domain.DNDActionImprovise) {
		t.Error("improvise should be valid")
	}
	if !domain.IsValidAbility(domain.AbilityWisdom) {
		t.Error("wisdom should be valid")
	}
	if !domain.IsValidSkill(domain.SkillStealth) {
		t.Error("stealth should be valid")
	}
	if domain.IsValidSkill("hacking") {
		t.Error("hacking should not be valid")
	}
}
