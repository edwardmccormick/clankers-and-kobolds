package inquiry

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestClassifyInquiryType(t *testing.T) {
	tests := []struct {
		input    string
		expected domain.DMInquiryType
	}{
		{"clarify_scene", domain.InquiryClarifyScene},
		{"clarify_mechanic", domain.InquiryClarifyMechanic},
		{"clarify_position", domain.InquiryClarifyPosition},
		{"inspect_at_glance", domain.InquiryInspectAtGlance},
		{"ask_possibility", domain.InquiryAskPossibility},
		{"ask_risk", domain.InquiryAskRisk},
		{"ask_rule", domain.InquiryAskRule},
		{"unknown_type", domain.InquiryClarifyScene},
		{"", domain.InquiryClarifyScene},
		{"CLARIFY_SCENE", domain.InquiryClarifyScene}, // case-sensitive, falls to default
	}

	for _, tc := range tests {
		result := classifyInquiryType(tc.input)
		if result != tc.expected {
			t.Errorf("classifyInquiryType(%q) = %q, want %q", tc.input, result, tc.expected)
		}
	}
}

func TestBuildUserPrompt(t *testing.T) {
	scene := &domain.Scene{
		Title:   "Ruined Chapel",
		Summary: "A crumbling stone chapel in the woods.",
		Entities: []domain.Entity{
			{Name: "Sister Halven", Kind: "npc", Disposition: "friendly", Visible: true, CurrentZoneID: "altar"},
			{Name: "Hidden Ghoul", Kind: "enemy", Disposition: "hostile", Visible: false},
		},
		Objects: []domain.SceneObject{
			{Name: "Brass Candelabra", Description: "A tarnished brass candelabra"},
		},
		Exits: []domain.SceneExit{
			{Direction: "down", Description: "Stairs to the crypt", Locked: false},
			{Direction: "east", Description: "Sealed iron door", Locked: true},
		},
	}
	character := &domain.PlayerCharacter{
		Name: "Thorin", Level: 3, Ancestry: "Dwarf", ClassName: "Fighter",
		HP: domain.HitPoints{Current: 25, Max: 30}, ArmorClass: 16,
		Position: domain.CharacterPosition{ZoneID: "nave"},
	}

	prompt := buildUserPrompt(scene, character, nil, "How far is the altar from me?")

	// Should contain key elements
	mustContain := []string{
		"Ruined Chapel",
		"Sister Halven",
		"Brass Candelabra",
		"down",
		"[locked]",
		"Thorin",
		"How far is the altar from me?",
		"nave",
	}
	for _, s := range mustContain {
		if !contains(prompt, s) {
			t.Errorf("prompt missing %q", s)
		}
	}

	// Hidden entities should NOT appear
	if contains(prompt, "Hidden Ghoul") {
		t.Error("prompt should not contain hidden entities")
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) > 0 && len(needle) > 0 && containsSubstr(haystack, needle)
}

func containsSubstr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
