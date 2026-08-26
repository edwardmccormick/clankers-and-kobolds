package context

import (
	"strings"
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestBuilderRespectsBudget(t *testing.T) {
	b := NewBuilder(50) // ~200 chars budget
	b.AddCustom("a", strings.Repeat("x", 300), 1)
	b.AddCustom("b", "should not appear", 2)

	result := b.Build()
	if strings.Contains(result, "should not appear") {
		t.Error("second section should be truncated")
	}
	if !strings.Contains(result, "[...truncated]") {
		t.Error("expected truncation marker")
	}
}

func TestBuilderIncludesAllSections(t *testing.T) {
	b := NewBuilder(10000)
	b.AddScene(&domain.Scene{Title: "Chapel", Summary: "A dark chapel"})
	b.AddCharacter(&domain.PlayerCharacter{Name: "Kael", Ancestry: "Human", ClassName: "Fighter", Level: 3, HP: domain.HitPoints{Current: 20, Max: 25}, ArmorClass: 16})
	b.AddCustom("extra", "custom info", 10)

	result := b.Build()
	if !strings.Contains(result, "Chapel") {
		t.Error("missing scene")
	}
	if !strings.Contains(result, "Kael") {
		t.Error("missing character")
	}
	if !strings.Contains(result, "custom info") {
		t.Error("missing custom section")
	}
}

func TestBuilderRecentMessages(t *testing.T) {
	msgs := make([]domain.GameMessage, 30)
	for i := range msgs {
		msgs[i] = domain.GameMessage{Speaker: "player", Content: "msg"}
	}

	b := NewBuilder(10000)
	b.AddRecentMessages(msgs, 10)

	result := b.Build()
	count := strings.Count(result, "[player]")
	if count != 10 {
		t.Errorf("expected 10 recent messages, got %d", count)
	}
}

func TestSceneCachePrecompute(t *testing.T) {
	cache := NewSceneCache()
	scene := &domain.Scene{
		ID:    "scene1",
		Title: "Chapel",
		Objects: []domain.SceneObject{
			{Name: "Lantern", Tags: []string{"light", "portable"}},
		},
		Exits: []domain.SceneExit{
			{Direction: "north", Locked: false},
			{Direction: "east", Locked: true},
		},
		Entities: []domain.Entity{
			{Name: "Halven", Kind: "npc", Disposition: "friendly", Visible: true, KnownToPlayer: true},
			{Name: "Hidden Assassin", Kind: "enemy", Visible: false, KnownToPlayer: false},
		},
		VisibleFacts: []string{"Candles flicker on the altar"},
	}

	cached := cache.Precompute(scene)

	if len(cached.VisibleFacts) != 1 {
		t.Errorf("visible facts = %d, want 1", len(cached.VisibleFacts))
	}
	if len(cached.InteractableObjs) != 1 {
		t.Errorf("objects = %d, want 1", len(cached.InteractableObjs))
	}
	if len(cached.PossibleExits) != 2 {
		t.Errorf("exits = %d, want 2", len(cached.PossibleExits))
	}
	if len(cached.AvailableNPCs) != 1 {
		t.Errorf("npcs = %d, want 1 (hidden enemy excluded)", len(cached.AvailableNPCs))
	}

	// Test cache hit
	got := cache.Get("scene1")
	if got == nil {
		t.Fatal("cache miss after precompute")
	}

	// Test invalidation
	cache.Invalidate("scene1")
	got = cache.Get("scene1")
	if got != nil {
		t.Error("cache should be empty after invalidation")
	}
}

func TestSceneCacheSummary(t *testing.T) {
	cached := &CachedScene{
		VisibleFacts:     []string{"altar glows"},
		InteractableObjs: []string{"Lantern [light]"},
		PossibleExits:    []string{"north", "east (locked)"},
		AvailableNPCs:    []string{"Halven (friendly)"},
	}

	summary := cached.Summary()
	if !strings.Contains(summary, "altar glows") {
		t.Error("missing facts")
	}
	if !strings.Contains(summary, "Lantern") {
		t.Error("missing objects")
	}
	if !strings.Contains(summary, "east (locked)") {
		t.Error("missing exits")
	}
}

func TestNarrationVerbosity(t *testing.T) {
	terse := domain.VerbosityHint(domain.VerbosityTerse)
	balanced := domain.VerbosityHint(domain.VerbosityBalanced)
	rich := domain.VerbosityHint(domain.VerbosityRich)

	if len(terse) == 0 || len(balanced) == 0 || len(rich) == 0 {
		t.Error("all verbosity hints should be non-empty")
	}
	if terse == rich {
		t.Error("terse and rich should differ")
	}
}
