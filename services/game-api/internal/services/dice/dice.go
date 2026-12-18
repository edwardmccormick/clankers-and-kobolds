package dice

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

var formulaRegex = regexp.MustCompile(`^(\d+)d(\d+)(k[hl]\d+)?([+-]\d+)?$`)

type ParsedFormula struct {
	Count    int
	Sides    int
	Modifier int
	// Keep > 0 keeps only the Keep highest (KeepHigh) or lowest dice,
	// e.g. 2d20kh1 is advantage, 2d20kl1 disadvantage.
	Keep     int
	KeepHigh bool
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
	if matches[4] != "" {
		modifier, _ = strconv.Atoi(matches[4])
	}
	keep, keepHigh := 0, false
	if matches[3] != "" {
		keep, _ = strconv.Atoi(matches[3][2:])
		keepHigh = matches[3][1] == 'h'
		if keep < 1 || keep > count {
			return nil, fmt.Errorf("keep count must be 1-%d, got %d", count, keep)
		}
	}

	if count < 1 || count > 100 {
		return nil, fmt.Errorf("dice count must be 1-100, got %d", count)
	}
	if sides < 2 || sides > 100 {
		return nil, fmt.Errorf("dice sides must be 2-100, got %d", sides)
	}

	return &ParsedFormula{Count: count, Sides: sides, Modifier: modifier, Keep: keep, KeepHigh: keepHigh}, nil
}

func Roll(formula string, purpose string) (*domain.RollEvent, error) {
	parsed, err := ParseFormula(formula)
	if err != nil {
		return nil, err
	}

	rolls := make([]int, parsed.Count)
	for i := 0; i < parsed.Count; i++ {
		n, err := cryptoRandInt(parsed.Sides)
		if err != nil {
			return nil, fmt.Errorf("random number generation failed: %w", err)
		}
		rolls[i] = n + 1
	}

	kept := rolls
	if parsed.Keep > 0 {
		sorted := slices.Clone(rolls)
		slices.Sort(sorted)
		if parsed.KeepHigh {
			kept = sorted[len(sorted)-parsed.Keep:]
		} else {
			kept = sorted[:parsed.Keep]
		}
	}
	total := 0
	for _, r := range kept {
		total += r
	}

	var natural *int
	if len(kept) == 1 {
		n := kept[0]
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
