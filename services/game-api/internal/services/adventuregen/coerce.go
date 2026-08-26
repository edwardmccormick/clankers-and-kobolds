package adventuregen

import (
	"encoding/json"
	"strconv"
	"strings"
)

// coerceJSON recursively walks raw JSON (unmarshaled to any) and fixes
// common LLM schema mistakes before strict unmarshaling into Go types.
// Rules applied:
//   - string where []string expected → wrap in single-element array
//   - string number where int expected (skills map values) → parse to float64
//
// The approach: unmarshal → walk/fix → re-marshal. This runs once per
// builder response and handles all nested fields generically.
func coerceJSON(raw string) string {
	var data any
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return raw
	}
	fixed := walkAndFix(data)
	out, err := json.Marshal(fixed)
	if err != nil {
		return raw
	}
	return string(out)
}

// Fields known to be []string in the domain types.
var arrayStringFields = map[string]bool{
	"sight": true, "sound": true, "smell": true, "atmosphere": true,
	"goals": true, "secrets": true, "tags": true, "adjacentZones": true,
	"visibleFacts": true, "constraints": true, "backupMethods": true,
	"priority": true, "onSuccess": true, "onFailure": true, "onMixed": true,
}

// Fields known to be map[string]int (skill maps).
var intMapFields = map[string]bool{
	"skills": true,
}

func walkAndFix(v any) any {
	switch val := v.(type) {
	case map[string]any:
		fixed := make(map[string]any, len(val))
		for k, child := range val {
			if arrayStringFields[k] {
				child = ensureStringSlice(child)
			}
			if intMapFields[k] {
				child = coerceIntMap(child)
			}
			fixed[k] = walkAndFix(child)
		}
		return fixed

	case []any:
		fixed := make([]any, len(val))
		for i, child := range val {
			fixed[i] = walkAndFix(child)
		}
		return fixed

	default:
		return v
	}
}

func ensureStringSlice(v any) any {
	switch val := v.(type) {
	case string:
		return []any{val}
	case []any:
		return val
	default:
		return v
	}
}

func coerceIntMap(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	fixed := make(map[string]any, len(m))
	for k, val := range m {
		switch sv := val.(type) {
		case string:
			s := strings.TrimSpace(sv)
			s = strings.TrimPrefix(s, "+")
			if n, err := strconv.Atoi(s); err == nil {
				fixed[k] = float64(n)
			} else {
				fixed[k] = float64(0)
			}
		default:
			fixed[k] = val
		}
	}
	return fixed
}
