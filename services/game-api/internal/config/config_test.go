package config

import (
	"testing"

	"github.com/joho/godotenv"
)

func TestDecisionEngineSelection(t *testing.T) {
	for _, tt := range []struct{ value, key, want string }{
		{"", "k", "jev"}, {"", "", "legacy"}, {"legacy", "k", "legacy"}, {" JEV ", "", "jev"},
		{"# jev | legacy", "k", "jev"}, {"typo", "", "legacy"},
	} {
		t.Setenv("DECISION_ENGINE", tt.value)
		t.Setenv("JEV_API_KEY", tt.key)
		if got := decisionEngine(); got != tt.want {
			t.Errorf("DECISION_ENGINE=%q: got %q, want %q", tt.value, got, tt.want)
		}
	}
}

func TestEnvExampleLeavesDecisionEngineEmpty(t *testing.T) {
	m, err := godotenv.Read("../../../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := m["DECISION_ENGINE"]; !ok || v != "" {
		t.Errorf("DECISION_ENGINE = %q", v)
	}
}
