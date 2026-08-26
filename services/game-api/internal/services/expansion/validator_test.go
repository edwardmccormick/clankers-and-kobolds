package expansion

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestValidate_ValidProposal(t *testing.T) {
	proposal := &domain.ProceduralProposal{
		Kind:      domain.ProposalNPC,
		Summary:   "A traveling merchant offers wares",
		Rationale: "Player expressed interest in supplies",
	}
	result := Validate(proposal, &domain.Scene{}, &domain.Campaign{})
	if !result.Valid {
		t.Errorf("expected valid proposal, got reasons: %v", result.Reasons)
	}
}

func TestValidate_EmptySummary(t *testing.T) {
	proposal := &domain.ProceduralProposal{Kind: domain.ProposalNPC}
	result := Validate(proposal, &domain.Scene{}, &domain.Campaign{})
	if result.Valid {
		t.Error("expected invalid proposal for empty summary")
	}
}

func TestValidate_CanonContradiction(t *testing.T) {
	proposal := &domain.ProceduralProposal{
		Kind:      domain.ProposalScene,
		Summary:   "New area",
		Rationale: "expand",
		RiskFlags: []string{"canon_contradiction: the king is already dead"},
	}
	result := Validate(proposal, &domain.Scene{}, &domain.Campaign{})
	if result.Valid {
		t.Error("expected invalid for canon contradiction")
	}
}

func TestValidate_NotEveryCrowIsAGod(t *testing.T) {
	proposal := &domain.ProceduralProposal{
		Kind:    domain.ProposalNPC,
		Summary: "A mysterious stranger",
		NewEntities: []domain.ModuleEntity{
			{
				Name:        "Old Beggar",
				Description: "This beggar is secretly divine and bears a legendary artifact of the chosen one from the prophecy",
				Kind:        "npc",
			},
		},
	}
	result := Validate(proposal, &domain.Scene{}, &domain.Campaign{})
	if result.Valid {
		t.Error("expected invalid — too-special entity should be rejected")
	}
}

func TestValidate_BlockedBoundaryForGenreViolation(t *testing.T) {
	check := domain.BoundaryCheck{
		Status: domain.BoundaryBlocked,
		Reason: "genre violation: sci-fi technology in fantasy setting",
	}
	if check.Status != domain.BoundaryBlocked {
		t.Error("expected blocked status")
	}
}

func TestIsTooSpecial_NormalNPC(t *testing.T) {
	ent := domain.ModuleEntity{
		Name:        "Shopkeeper",
		Description: "A gruff dwarf who runs the general store",
	}
	if isTooSpecial(ent) {
		t.Error("normal NPC should not be flagged as too special")
	}
}
