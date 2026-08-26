package dice

import (
	"testing"
)

func TestParseFormula(t *testing.T) {
	tests := []struct {
		input    string
		count    int
		sides    int
		modifier int
		wantErr  bool
	}{
		{"1d20", 1, 20, 0, false},
		{"1d20+5", 1, 20, 5, false},
		{"2d6+3", 2, 6, 3, false},
		{"1d20-2", 1, 20, -2, false},
		{"3d8", 3, 8, 0, false},
		{"1d6+0", 1, 6, 0, false},
		{"", 0, 0, 0, true},
		{"d20", 0, 0, 0, true},
		{"1d", 0, 0, 0, true},
		{"abc", 0, 0, 0, true},
		{"0d20", 0, 0, 0, true},
		{"1d1", 0, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			p, err := ParseFormula(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error for %q", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.input, err)
			}
			if p.Count != tt.count {
				t.Errorf("count: got %d, want %d", p.Count, tt.count)
			}
			if p.Sides != tt.sides {
				t.Errorf("sides: got %d, want %d", p.Sides, tt.sides)
			}
			if p.Modifier != tt.modifier {
				t.Errorf("modifier: got %d, want %d", p.Modifier, tt.modifier)
			}
		})
	}
}

func TestRoll(t *testing.T) {
	t.Run("1d20+5 produces valid result", func(t *testing.T) {
		result, err := Roll("1d20+5", "test roll")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.Rolls) != 1 {
			t.Fatalf("expected 1 roll, got %d", len(result.Rolls))
		}
		if result.Rolls[0] < 1 || result.Rolls[0] > 20 {
			t.Errorf("roll out of range: %d", result.Rolls[0])
		}
		if result.Total != result.Rolls[0]+5 {
			t.Errorf("total %d != roll %d + 5", result.Total, result.Rolls[0])
		}
		if result.Natural == nil || *result.Natural != result.Rolls[0] {
			t.Error("natural should equal single die roll")
		}
		if result.Purpose != "test roll" {
			t.Errorf("purpose: got %q, want %q", result.Purpose, "test roll")
		}
	})

	t.Run("2d6+3 produces valid result", func(t *testing.T) {
		result, err := Roll("2d6+3", "damage")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.Rolls) != 2 {
			t.Fatalf("expected 2 rolls, got %d", len(result.Rolls))
		}
		for i, r := range result.Rolls {
			if r < 1 || r > 6 {
				t.Errorf("roll[%d] out of range: %d", i, r)
			}
		}
		expectedTotal := result.Rolls[0] + result.Rolls[1] + 3
		if result.Total != expectedTotal {
			t.Errorf("total %d != expected %d", result.Total, expectedTotal)
		}
		if result.Natural != nil {
			t.Error("natural should be nil for multi-die rolls")
		}
	})

	t.Run("range check over many rolls", func(t *testing.T) {
		for i := 0; i < 100; i++ {
			result, err := Roll("1d6", "range test")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.Total < 1 || result.Total > 6 {
				t.Errorf("1d6 total out of range: %d", result.Total)
			}
		}
	})
}
