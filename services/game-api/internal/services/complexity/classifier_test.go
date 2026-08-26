package complexity

import (
	"testing"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

func TestClassifyTrivial(t *testing.T) {
	c := Classify("", "")
	if c.Complexity != domain.ComplexityTrivial {
		t.Errorf("empty input = %q, want trivial", c.Complexity)
	}
	if c.Estimate.CostClass != domain.CostFreeish {
		t.Errorf("cost class = %q, want freeish", c.Estimate.CostClass)
	}
}

func TestClassifyPickUpLantern(t *testing.T) {
	c := Classify("", "I pick up the lantern")
	if c.Complexity != domain.ComplexitySimple {
		t.Errorf("'pick up the lantern' = %q, want simple", c.Complexity)
	}
}

func TestClassifyPickLock(t *testing.T) {
	c := Classify("", "I pick the lock quietly")
	if c.Complexity != domain.ComplexityAdjudicated {
		t.Errorf("'pick the lock quietly' = %q, want adjudicated", c.Complexity)
	}
}

func TestClassifyAttack(t *testing.T) {
	c := Classify("", "I attack the goblin with my sword")
	if c.Complexity != domain.ComplexityAdjudicated {
		t.Errorf("'attack the goblin' = %q, want adjudicated", c.Complexity)
	}
}

func TestClassifyComplex(t *testing.T) {
	c := Classify("", "I deceive the guards while my ally flanks them")
	if c.Complexity != domain.ComplexityComplex {
		t.Errorf("'deceive while flanks' = %q, want complex", c.Complexity)
	}
}

func TestClassifyExpansion(t *testing.T) {
	c := Classify("", "I abandon the dungeon and follow the mule driver")
	if c.Complexity != domain.ComplexityExpansion {
		t.Errorf("'abandon the dungeon' = %q, want expansion", c.Complexity)
	}
}

func TestClassifyLeave(t *testing.T) {
	c := Classify("", "I leave the chapel and head outside")
	if c.Complexity != domain.ComplexityExpansion {
		t.Errorf("'leave the chapel' = %q, want expansion", c.Complexity)
	}
}

func TestClassifyDialogue(t *testing.T) {
	c := Classify("Hello there, friend", "")
	if c.Complexity != domain.ComplexitySimple {
		t.Errorf("dialogue only = %q, want simple", c.Complexity)
	}
}

func TestClassifyLookAround(t *testing.T) {
	c := Classify("", "I look around the room")
	if c.Complexity != domain.ComplexitySimple {
		t.Errorf("'look around' = %q, want simple", c.Complexity)
	}
}

func TestCostEstimateFields(t *testing.T) {
	c := Classify("", "I attack the orc")
	if c.Estimate.MaxBudgetUSD <= 0 {
		t.Error("expected positive max budget")
	}
	if c.Estimate.ExpectedCalls <= 0 {
		t.Error("expected positive expected calls")
	}
	if c.Estimate.Reason == "" {
		t.Error("expected non-empty reason")
	}
}
