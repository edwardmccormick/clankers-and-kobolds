package adventuregen

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestAssembleModule_BasicStitching(t *testing.T) {
	plan := &PlannerOutput{
		Slug: "test-adventure",
		Campaign: domain.ModuleCampaign{
			Title:      "Test Adventure",
			Genre:      "fantasy",
			Ruleset:    "mvp_fantasy",
			Strictness: "balanced",
		},
		Characters: []CharacterBrief{
			{Slug: "hero", Name: "Test Hero", Ancestry: "Human", ClassName: "Fighter", Level: 3, StartingScene: "tavern"},
		},
		Scenes: []SceneBrief{
			{Slug: "tavern", Title: "The Tavern"},
			{Slug: "dungeon", Title: "The Dungeon"},
		},
	}

	builtScenes := []domain.ModuleScene{
		{Slug: "tavern", Title: "The Tavern", Exits: []domain.ModuleExit{{Direction: "east", TargetScene: "dungeon"}}},
		{Slug: "dungeon", Title: "The Dungeon", Exits: []domain.ModuleExit{{Direction: "west", TargetScene: "tavern"}}},
	}

	mod := assembleModule(plan, builtScenes)

	if mod.Schema != "referee-loop-module-v1" {
		t.Errorf("schema = %q, want referee-loop-module-v1", mod.Schema)
	}
	if mod.Slug != "test-adventure" {
		t.Errorf("slug = %q, want test-adventure", mod.Slug)
	}
	if len(mod.Scenes) != 2 {
		t.Fatalf("scenes = %d, want 2", len(mod.Scenes))
	}
	if mod.Scenes[0].Slug != "tavern" {
		t.Errorf("first scene slug = %q, want tavern", mod.Scenes[0].Slug)
	}
	if len(mod.Scenes[0].Exits) != 1 {
		t.Errorf("tavern exits = %d, want 1", len(mod.Scenes[0].Exits))
	}
	if len(mod.CharacterTemplates) != 1 {
		t.Fatalf("chars = %d, want 1", len(mod.CharacterTemplates))
	}
	if mod.CharacterTemplates[0].Name != "Test Hero" {
		t.Errorf("char name = %q, want Test Hero", mod.CharacterTemplates[0].Name)
	}
}

func TestAssembleModule_PrunesBadExits(t *testing.T) {
	plan := &PlannerOutput{
		Slug:     "pruning-test",
		Campaign: domain.ModuleCampaign{Title: "Pruning"},
		Scenes:   []SceneBrief{{Slug: "room"}},
	}

	builtScenes := []domain.ModuleScene{
		{
			Slug: "room",
			Exits: []domain.ModuleExit{
				{Direction: "north", TargetScene: "nonexistent"},
				{Direction: "south", TargetScene: ""},
			},
		},
	}

	mod := assembleModule(plan, builtScenes)

	if len(mod.Scenes[0].Exits) != 1 {
		t.Errorf("exits = %d, want 1 (empty target kept, nonexistent pruned)", len(mod.Scenes[0].Exits))
	}
	if mod.Scenes[0].Exits[0].Direction != "south" {
		t.Errorf("kept exit direction = %q, want south", mod.Scenes[0].Exits[0].Direction)
	}
}

func TestAssembleModule_NilCoalescing(t *testing.T) {
	plan := &PlannerOutput{
		Slug:     "nil-test",
		Campaign: domain.ModuleCampaign{Title: "Nil"},
		Scenes:   []SceneBrief{{Slug: "empty"}},
	}

	builtScenes := []domain.ModuleScene{{Slug: "empty"}}

	mod := assembleModule(plan, builtScenes)
	scene := mod.Scenes[0]

	if scene.Exits == nil {
		t.Error("exits should be empty slice, not nil")
	}
	if scene.Clocks == nil {
		t.Error("clocks should be empty slice, not nil")
	}
	if scene.HiddenFacts == nil {
		t.Error("hiddenFacts should be empty slice, not nil")
	}
	if scene.VisibleFacts == nil {
		t.Error("visibleFacts should be empty slice, not nil")
	}
	if scene.Zones == nil {
		t.Error("zones should be empty slice, not nil")
	}
	if scene.Entities == nil {
		t.Error("entities should be empty slice, not nil")
	}
	if scene.Objects == nil {
		t.Error("objects should be empty slice, not nil")
	}
}

func TestBuildCharacterTemplates_ClassDefaults(t *testing.T) {
	briefs := []CharacterBrief{
		{Slug: "warrior", Name: "Warrior", ClassName: "Fighter", Level: 3, Ancestry: "Dwarf", StartingScene: "start"},
		{Slug: "mage", Name: "Mage", ClassName: "Wizard", Level: 1, Ancestry: "Elf", StartingScene: "start"},
	}

	chars := buildCharacterTemplates(briefs)

	if len(chars) != 2 {
		t.Fatalf("chars = %d, want 2", len(chars))
	}

	fighter := chars[0]
	if fighter.HP.Max != 12+(3-1)*(12/2+1) {
		t.Errorf("fighter HP = %d, want %d", fighter.HP.Max, 12+(3-1)*(12/2+1))
	}
	if fighter.ArmorClass != 16 {
		t.Errorf("fighter AC = %d, want 16", fighter.ArmorClass)
	}
	if fighter.Attributes.Strength != 16 {
		t.Errorf("fighter STR = %d, want 16", fighter.Attributes.Strength)
	}

	wizard := chars[1]
	if wizard.HP.Max != 8 {
		t.Errorf("wizard lv1 HP = %d, want 8", wizard.HP.Max)
	}
	if wizard.ArmorClass != 12 {
		t.Errorf("wizard AC = %d, want 12", wizard.ArmorClass)
	}
}

func TestDefaultBatches(t *testing.T) {
	scenes := []SceneBrief{
		{Slug: "a", Complexity: "simple"},
		{Slug: "b", Complexity: "elaborate"},
		{Slug: "c", Complexity: "simple"},
		{Slug: "d", Complexity: "elaborate"},
	}

	batches := defaultBatches(scenes)

	if len(batches) != 3 {
		t.Fatalf("batches = %d, want 3 (1 simple group + 2 elaborate)", len(batches))
	}
	if batches[0].UseElaborate {
		t.Error("first batch should be simple")
	}
	if len(batches[0].SceneSlugs) != 2 {
		t.Errorf("simple batch has %d slugs, want 2", len(batches[0].SceneSlugs))
	}
	if !batches[1].UseElaborate || !batches[2].UseElaborate {
		t.Error("elaborate batches should have UseElaborate=true")
	}
}
