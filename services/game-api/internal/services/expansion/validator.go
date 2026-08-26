package expansion

import (
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ValidationResult struct {
	Valid    bool     `json:"valid"`
	Reasons []string `json:"reasons,omitempty"`
}

func Validate(proposal *domain.ProceduralProposal, scene *domain.Scene, campaign *domain.Campaign) ValidationResult {
	var reasons []string

	if proposal.Summary == "" {
		reasons = append(reasons, "proposal has no summary")
	}

	if proposal.Kind == "" {
		reasons = append(reasons, "proposal has no kind")
	}

	for _, flag := range proposal.RiskFlags {
		lower := strings.ToLower(flag)
		if strings.Contains(lower, "canon_contradiction") {
			reasons = append(reasons, "proposal contradicts established canon: "+flag)
		}
		if strings.Contains(lower, "hidden_fact_reveal") {
			reasons = append(reasons, "proposal prematurely reveals hidden facts: "+flag)
		}
		if strings.Contains(lower, "overpowered") {
			reasons = append(reasons, "proposal provides overpowered rewards: "+flag)
		}
		if strings.Contains(lower, "conflict_bypass") {
			reasons = append(reasons, "proposal cheaply bypasses conflict: "+flag)
		}
	}

	for _, ent := range proposal.NewEntities {
		if isTooSpecial(ent) {
			reasons = append(reasons, "not every crow is a god — "+ent.Name+" is too special for an incidental NPC")
		}
	}

	return ValidationResult{
		Valid:   len(reasons) == 0,
		Reasons: reasons,
	}
}

func isTooSpecial(ent domain.ModuleEntity) bool {
	desc := strings.ToLower(ent.Description)
	specialIndicators := []string{"secretly divine", "actually a god", "legendary artifact", "chosen one", "prophecy"}
	count := 0
	for _, indicator := range specialIndicators {
		if strings.Contains(desc, indicator) {
			count++
		}
	}
	return count >= 2
}
