package dice

import "testing"

func TestParseKeepFormula(t *testing.T) {
	for _, tt := range []struct {
		in       string
		keep     int
		keepHigh bool
		wantErr  bool
	}{
		{"2d20kh1", 1, true, false},
		{"2d20kl1", 1, false, false},
		{"4d6kh3", 3, true, false},
		{"2d20kh3", 0, false, true}, // can't keep more dice than rolled
		{"2d20kh0", 0, false, true},
	} {
		p, err := ParseFormula(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("%s: want error", tt.in)
			}
			continue
		}
		if err != nil || p.Keep != tt.keep || p.KeepHigh != tt.keepHigh {
			t.Errorf("%s: %+v %v", tt.in, p, err)
		}
	}
}

func TestRollAdvantageKeepsHighest(t *testing.T) {
	for i := 0; i < 200; i++ {
		r, err := Roll("2d20kh1", "adv")
		if err != nil {
			t.Fatal(err)
		}
		hi := max(r.Rolls[0], r.Rolls[1])
		if len(r.Rolls) != 2 || r.Natural == nil || *r.Natural != hi || r.Total != hi {
			t.Fatalf("advantage roll %+v", r)
		}
	}
}

func TestRollDisadvantageKeepsLowest(t *testing.T) {
	for i := 0; i < 200; i++ {
		r, err := Roll("2d20kl1", "dis")
		if err != nil {
			t.Fatal(err)
		}
		lo := min(r.Rolls[0], r.Rolls[1])
		if r.Natural == nil || *r.Natural != lo || r.Total != lo {
			t.Fatalf("disadvantage roll %+v", r)
		}
	}
}
