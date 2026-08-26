package adventuregen

import (
	"encoding/json"
	"testing"
)

func TestCoerceJSON_StringToArray(t *testing.T) {
	input := `{"scenes":[{"sensory":{"sight":"dim torchlight","sound":["dripping water"],"smell":"damp stone","atmosphere":"tense"}}]}`
	result := coerceJSON(input)

	var data struct {
		Scenes []struct {
			Sensory struct {
				Sight      []string `json:"sight"`
				Sound      []string `json:"sound"`
				Smell      []string `json:"smell"`
				Atmosphere []string `json:"atmosphere"`
			} `json:"sensory"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		t.Fatalf("unmarshal failed: %v\ncoerced: %s", err, result)
	}

	if len(data.Scenes[0].Sensory.Sight) != 1 || data.Scenes[0].Sensory.Sight[0] != "dim torchlight" {
		t.Errorf("sight not coerced: %v", data.Scenes[0].Sensory.Sight)
	}
	if len(data.Scenes[0].Sensory.Sound) != 1 || data.Scenes[0].Sensory.Sound[0] != "dripping water" {
		t.Errorf("sound array should be preserved: %v", data.Scenes[0].Sensory.Sound)
	}
	if len(data.Scenes[0].Sensory.Atmosphere) != 1 || data.Scenes[0].Sensory.Atmosphere[0] != "tense" {
		t.Errorf("atmosphere not coerced: %v", data.Scenes[0].Sensory.Atmosphere)
	}
}

func TestCoerceJSON_GoalsAsString(t *testing.T) {
	input := `{"scenes":[{"entities":[{"goals":"guard the door","secrets":"knows the password"}]}]}`
	result := coerceJSON(input)

	var data struct {
		Scenes []struct {
			Entities []struct {
				Goals   []string `json:"goals"`
				Secrets []string `json:"secrets"`
			} `json:"entities"`
		} `json:"scenes"`
	}
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		t.Fatalf("unmarshal failed: %v\ncoerced: %s", err, result)
	}

	if len(data.Scenes[0].Entities[0].Goals) != 1 || data.Scenes[0].Entities[0].Goals[0] != "guard the door" {
		t.Errorf("goals not coerced: %v", data.Scenes[0].Entities[0].Goals)
	}
	if len(data.Scenes[0].Entities[0].Secrets) != 1 || data.Scenes[0].Entities[0].Secrets[0] != "knows the password" {
		t.Errorf("secrets not coerced: %v", data.Scenes[0].Entities[0].Secrets)
	}
}

func TestCoerceJSON_SkillsAsStrings(t *testing.T) {
	input := `{"characters":[{"skills":{"stealth":"+5","athletics":"3","lore":"proficient"}}]}`
	result := coerceJSON(input)

	var data struct {
		Characters []struct {
			Skills map[string]int `json:"skills"`
		} `json:"characters"`
	}
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		t.Fatalf("unmarshal failed: %v\ncoerced: %s", err, result)
	}

	skills := data.Characters[0].Skills
	if skills["stealth"] != 5 {
		t.Errorf("stealth: got %d, want 5", skills["stealth"])
	}
	if skills["athletics"] != 3 {
		t.Errorf("athletics: got %d, want 3", skills["athletics"])
	}
	if skills["lore"] != 0 {
		t.Errorf("lore (non-numeric): got %d, want 0", skills["lore"])
	}
}

func TestCoerceJSON_AlreadyCorrect(t *testing.T) {
	input := `{"scenes":[{"sensory":{"sight":["torches","shadows"],"sound":["dripping"]},"entities":[{"goals":["guard","patrol"],"secrets":["key hidden"]}]}],"characters":[{"skills":{"stealth":5}}]}`
	result := coerceJSON(input)

	var data struct {
		Scenes []struct {
			Sensory struct {
				Sight []string `json:"sight"`
				Sound []string `json:"sound"`
			} `json:"sensory"`
			Entities []struct {
				Goals   []string `json:"goals"`
				Secrets []string `json:"secrets"`
			} `json:"entities"`
		} `json:"scenes"`
		Characters []struct {
			Skills map[string]int `json:"skills"`
		} `json:"characters"`
	}
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(data.Scenes[0].Sensory.Sight) != 2 {
		t.Errorf("sight should remain 2 items: %v", data.Scenes[0].Sensory.Sight)
	}
	if data.Characters[0].Skills["stealth"] != 5 {
		t.Errorf("stealth should remain 5: %d", data.Characters[0].Skills["stealth"])
	}
}
