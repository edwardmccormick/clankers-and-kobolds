package complexity

import (
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type Classification struct {
	Complexity domain.TurnComplexity
	Estimate   domain.CostEstimate
}

func Classify(say, do string) Classification {
	input := strings.ToLower(say + " " + do)
	input = strings.TrimSpace(input)

	complexity := classifyInput(input)

	costClass := domain.ComplexityToCostClass[complexity]
	budget := domain.ComplexityBudgets[complexity]

	return Classification{
		Complexity: complexity,
		Estimate: domain.CostEstimate{
			CostClass:     costClass,
			Reason:        reasonFor(complexity),
			ExpectedCalls: expectedCallsFor(complexity),
			MaxBudgetUSD:  budget,
		},
	}
}

func classifyInput(input string) domain.TurnComplexity {
	if input == "" {
		return domain.ComplexityTrivial
	}

	if matchesExpansion(input) {
		return domain.ComplexityExpansion
	}

	if matchesComplex(input) {
		return domain.ComplexityComplex
	}

	if matchesAdjudicated(input) {
		return domain.ComplexityAdjudicated
	}

	if matchesSimple(input) {
		return domain.ComplexitySimple
	}

	return domain.ComplexityAdjudicated
}

var expansionPhrases = []string{
	"leave", "abandon", "depart", "exit the", "go to",
	"travel to", "head to", "journey to", "set out",
	"follow the road", "follow the path", "follow the trail",
}

func matchesExpansion(input string) bool {
	for _, phrase := range expansionPhrases {
		if strings.Contains(input, phrase) {
			return true
		}
	}
	return false
}

var complexIndicators = []string{
	"while", "meanwhile", "simultaneously", "and then",
	"deceive", "distract", "flank", "coordinate",
	"ambush", "trap", "negotiate", "persuade and",
	"bluff", "feint",
}

func matchesComplex(input string) bool {
	for _, ind := range complexIndicators {
		if strings.Contains(input, ind) {
			return true
		}
	}
	return false
}

var adjudicatedVerbs = []string{
	"attack", "cast", "pick the lock", "pick lock",
	"climb", "jump", "sneak", "stealth", "hide",
	"disarm", "dodge", "parry", "block",
	"search", "investigate", "examine closely",
	"persuade", "intimidate", "deceive",
	"grapple", "shove", "dash", "disengage",
	"use ability", "use skill",
}

func matchesAdjudicated(input string) bool {
	for _, verb := range adjudicatedVerbs {
		if strings.Contains(input, verb) {
			return true
		}
	}
	return false
}

var trivialVerbs = []string{
	"look", "look around", "wait", "rest",
	"say", "speak", "talk", "ask",
	"sit", "stand", "nod",
	"pick up", "grab", "take", "put down", "drop",
	"open", "close", "read", "eat", "drink",
}

func matchesSimple(input string) bool {
	for _, verb := range trivialVerbs {
		if strings.Contains(input, verb) {
			return true
		}
	}
	// Short inputs without action keywords are simple
	if len(strings.Fields(input)) <= 4 {
		return true
	}
	return false
}

func reasonFor(c domain.TurnComplexity) string {
	switch c {
	case domain.ComplexityTrivial:
		return "no meaningful action"
	case domain.ComplexitySimple:
		return "simple action or dialogue"
	case domain.ComplexityAdjudicated:
		return "requires dice roll or skill check"
	case domain.ComplexityComplex:
		return "multi-step or coordinated action"
	case domain.ComplexityExpansion:
		return "scene transition or procedural generation"
	default:
		return "unknown"
	}
}

func expectedCallsFor(c domain.TurnComplexity) int {
	switch c {
	case domain.ComplexityTrivial:
		return 1
	case domain.ComplexitySimple:
		return 2
	case domain.ComplexityAdjudicated:
		return 3
	case domain.ComplexityComplex:
		return 4
	case domain.ComplexityExpansion:
		return 6
	default:
		return 3
	}
}
