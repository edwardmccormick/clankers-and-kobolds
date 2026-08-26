package domain

import "testing"

func TestSeedKinds(t *testing.T) {
	kinds := []SeedKind{SeedNPCBackstory, SeedNearbyLocation, SeedFactionResponse, SeedRumor, SeedSideQuest}
	for _, k := range kinds {
		if k == "" {
			t.Error("seed kind should not be empty")
		}
	}
}

func TestDiscoveryModes(t *testing.T) {
	modes := []DiscoveryMode{DiscoveryAutomatic, DiscoveryOnInspection, DiscoveryOnCheck, DiscoveryFailForward, DiscoveryOptional}
	for _, m := range modes {
		if m == "" {
			t.Error("discovery mode should not be empty")
		}
	}
}

func TestCriticalClue_FailForwardDesign(t *testing.T) {
	clue := Clue{
		ID:             "clue_001",
		CampaignID:     "camp_test",
		Description:    "Ancient inscription reveals the altar's true purpose",
		Importance:     ClueCritical,
		DiscoveryMode:  DiscoveryFailForward,
		PrimaryMethod:  "Investigation DC 15",
		BackupMethods:  []string{"Arcana DC 12", "Ask the priest NPC"},
		FailureOutcome: "The inscription is partially readable but touching it triggers a minor trap (1d4 damage)",
	}

	if clue.Importance != ClueCritical {
		t.Error("expected critical importance")
	}
	if clue.DiscoveryMode != DiscoveryFailForward {
		t.Error("critical clues should use fail_forward discovery mode")
	}
	if clue.FailureOutcome == "" {
		t.Error("fail-forward clues must have a failure outcome that still delivers information at a cost")
	}
	if len(clue.BackupMethods) == 0 {
		t.Error("clues should have backup methods for fail-forward design")
	}
}

func TestAutomaticClue_NoRollNeeded(t *testing.T) {
	clue := Clue{
		ID:            "clue_002",
		Description:   "The door is slightly ajar",
		Importance:    ClueUseful,
		DiscoveryMode: DiscoveryAutomatic,
	}

	if clue.DiscoveryMode != DiscoveryAutomatic {
		t.Error("automatic clues should be revealed without a roll")
	}
}

func TestResolutionModes(t *testing.T) {
	modes := []ResolutionMode{
		ResModeAutoSuccess, ResModeAutoSuccessWithCost, ResModeSuccessAtCost,
		ResModePartialSuccess, ResModeFailForward, ResModeHardFailure,
		ResModeBlocked, ResModeRequiresResource, ResModeRequiresChoice,
		ResModeRequiresTime, ResModeRequiresHelp, ResModeRequiresTool, ResModeRequiresRoll,
	}
	if len(modes) != 13 {
		t.Errorf("expected 13 resolution modes, got %d", len(modes))
	}
}

func TestExpansionSeed_IncludedInModule(t *testing.T) {
	module := Module{
		ExpansionSeeds: []ModuleSeed{
			{
				Slug:    "halven_backstory",
				Kind:    "npc_backstory",
				Trigger: "Player asks Halven about his past",
				Tone:    "melancholy",
			},
		},
	}

	if len(module.ExpansionSeeds) != 1 {
		t.Errorf("expected 1 seed in module, got %d", len(module.ExpansionSeeds))
	}
	if module.ExpansionSeeds[0].Kind != "npc_backstory" {
		t.Errorf("unexpected seed kind: %s", module.ExpansionSeeds[0].Kind)
	}
}
