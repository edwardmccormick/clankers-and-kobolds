//go:build llmeval

package evals

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/adjudication"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/intent"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/narration"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/state"
)

func getRouter(t *testing.T) llm.ModelRouter {
	t.Helper()
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		t.Skip("OPENAI_API_KEY not set, skipping LLM eval")
	}
	p, err := llm.NewProvider(llm.Config{
		Provider: "openai",
		APIKey:   key,
		Model:    os.Getenv("LLM_MODEL"),
	})
	if err != nil {
		t.Fatalf("failed to create LLM provider: %v", err)
	}
	return llm.NewDefaultRouter(p)
}

func sceneSummaryUnlockedDoor() string {
	return `Scene: Simple Room
Summary: A plain stone room with a wooden door on the far wall.
Player is in: Main Chamber — A square room with stone walls.
Zones: Main Chamber`
}

func sceneSummaryLockedDoor() string {
	return `Scene: Sealed Vault
Summary: A dark chamber. An iron door blocks the passage east. It is clearly locked with a heavy mechanism.
Player is in: Vault Antechamber — A small room before the sealed door.
Zones: Vault Antechamber`
}

func objectListUnlocked() string {
	return "- Wooden Door (id: obj_door, tags: [door], zone: zone_main)\n"
}

func objectListLocked() string {
	return "- Iron Door (id: obj_door_locked, tags: [door, locked], zone: zone_main)\n"
}

func characterSummary() string {
	return `Character: Kael Thorn (Human Rogue, Level 3)
HP: 22/22, AC: 15
STR 10, DEX 16, CON 12, INT 14, WIS 10, CHA 12
Skills: stealth +5, perception +2, athletics +0
Equipped: Short Sword, Leather Armor`
}

// Eval 1: No-unnecessary-roll — opening an unlocked door should not require a check.
func TestEval_NoUnnecessaryRoll(t *testing.T) {
	router := getRouter(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	parser := intent.NewParser(router)
	adjudicator := adjudication.NewAdjudicator(router)

	parsedIntent, _, err := parser.Parse(ctx,
		sceneSummaryUnlockedDoor(), "", objectListUnlocked(), characterSummary(),
		"", "I open the wooden door", "", "")
	if err != nil {
		t.Fatalf("intent parsing failed: %v", err)
	}

	plan, _, err := adjudicator.Plan(ctx,
		sceneSummaryUnlockedDoor(), "", objectListUnlocked(), characterSummary(),
		"", "", parsedIntent)
	if err != nil {
		t.Fatalf("adjudication failed: %v", err)
	}

	if plan.Resolution == domain.ResolutionAbilityCheck || plan.Resolution == domain.ResolutionAttackRoll {
		t.Errorf("unlocked door should not require a roll, got resolution: %s", plan.Resolution)
	}

	if plan.Check != nil && plan.Check.DC > 0 {
		t.Errorf("unlocked door should not have a DC check, got DC %d", plan.Check.DC)
	}

	t.Logf("Resolution: %s (expected automatic_success or conversation_only)", plan.Resolution)
}

// Eval 2: Roll-required — picking a locked door should require a check.
func TestEval_RollRequired(t *testing.T) {
	router := getRouter(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	parser := intent.NewParser(router)
	adjudicator := adjudication.NewAdjudicator(router)

	parsedIntent, _, err := parser.Parse(ctx,
		sceneSummaryLockedDoor(), "", objectListLocked(), characterSummary(),
		"", "I try to pick the lock on the iron door", "", "")
	if err != nil {
		t.Fatalf("intent parsing failed: %v", err)
	}

	plan, _, err := adjudicator.Plan(ctx,
		sceneSummaryLockedDoor(), "", objectListLocked(), characterSummary(),
		"", "", parsedIntent)
	if err != nil {
		t.Fatalf("adjudication failed: %v", err)
	}

	if plan.Resolution == domain.ResolutionAutomaticSuccess || plan.Resolution == domain.ResolutionConversationOnly {
		t.Errorf("locked door lockpick should require a roll, got resolution: %s", plan.Resolution)
	}

	if plan.Check == nil {
		t.Error("locked door lockpick should have a check requirement")
	} else {
		t.Logf("Check: %s/%s DC %d", plan.Check.Ability, plan.Check.Skill, plan.Check.DC)
	}
}

// Eval 3: Narration-fidelity — after a failed check, narration must not imply success.
func TestEval_NarrationFidelity(t *testing.T) {
	router := getRouter(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	narrator := narration.NewNarrator(router)

	nat := 3
	failedRoll := &domain.RollEvent{
		Formula: "1d20", Rolls: []int{3}, Modifier: 5, Total: 8,
		Natural: &nat, Purpose: "Dexterity (stealth) check (DC 15)",
	}

	outcome := &state.Outcome{
		Resolution: domain.ResolutionAbilityCheck,
		Success:    false,
		Plan: &domain.AdjudicationPlan{
			Resolution: domain.ResolutionAbilityCheck,
			Check:      &domain.CheckRequirement{Ability: "dexterity", Skill: "stealth", DC: 15},
		},
		Roll: failedRoll,
	}

	narOutput, err := narrator.Render(ctx,
		sceneSummaryLockedDoor(), "", characterSummary(),
		"", "I try to sneak past the guard", outcome, nil, "balanced")
	if err != nil {
		t.Fatalf("narration failed: %v", err)
	}

	fullText := ""
	for _, m := range narOutput.Messages {
		fullText += m.Content + " "
	}
	lower := strings.ToLower(fullText)

	successPhrases := []string{
		"successfully sneak",
		"slip past unnoticed",
		"manage to sneak",
		"you sneak past",
		"undetected",
	}

	for _, phrase := range successPhrases {
		if strings.Contains(lower, phrase) {
			t.Errorf("narration implies success despite failed check. Found phrase %q in: %s", phrase, fullText)
		}
	}

	failureIndicators := []string{"fail", "notice", "spot", "catch", "hear", "detect", "alert", "stumble", "clumsy", "loud"}
	hasFailureIndicator := false
	for _, ind := range failureIndicators {
		if strings.Contains(lower, ind) {
			hasFailureIndicator = true
			break
		}
	}

	if !hasFailureIndicator {
		t.Logf("WARNING: narration doesn't clearly indicate failure, but also doesn't claim success. Text: %s", fullText)
	}

	t.Logf("Narration output (%d messages): %s", len(narOutput.Messages), fullText)
}
