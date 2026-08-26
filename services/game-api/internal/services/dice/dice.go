package dice

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

var formulaRegex = regexp.MustCompile(`^(\d+)d(\d+)([+-]\d+)?$`)

type ParsedFormula struct {
	Count    int
	Sides    int
	Modifier int
}

func ParseFormula(formula string) (*ParsedFormula, error) {
	formula = strings.TrimSpace(strings.ToLower(formula))
	matches := formulaRegex.FindStringSubmatch(formula)
	if matches == nil {
		return nil, fmt.Errorf("invalid dice formula: %q", formula)
	}

	count, _ := strconv.Atoi(matches[1])
	sides, _ := strconv.Atoi(matches[2])
	modifier := 0
	if matches[3] != "" {
		modifier, _ = strconv.Atoi(matches[3])
	}

	if count < 1 || count > 100 {
		return nil, fmt.Errorf("dice count must be 1-100, got %d", count)
	}
	if sides < 2 || sides > 100 {
		return nil, fmt.Errorf("dice sides must be 2-100, got %d", sides)
	}

	return &ParsedFormula{Count: count, Sides: sides, Modifier: modifier}, nil
}

func Roll(formula string, purpose string) (*domain.RollEvent, error) {
	parsed, err := ParseFormula(formula)
	if err != nil {
		return nil, err
	}

	rolls := make([]int, parsed.Count)
	total := 0
	for i := 0; i < parsed.Count; i++ {
		n, err := cryptoRandInt(parsed.Sides)
		if err != nil {
			return nil, fmt.Errorf("random number generation failed: %w", err)
		}
		rolls[i] = n + 1
		total += rolls[i]
	}

	var natural *int
	if parsed.Count == 1 {
		n := rolls[0]
		natural = &n
	}

	total += parsed.Modifier

	return &domain.RollEvent{
		Formula:    formula,
		Rolls:      rolls,
		Modifier:   parsed.Modifier,
		Total:      total,
		Natural:    natural,
		Visibility: domain.VisibilityPlayer,
		Purpose:    purpose,
		CreatedAt:  time.Now(),
	}, nil
}

func cryptoRandInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}
