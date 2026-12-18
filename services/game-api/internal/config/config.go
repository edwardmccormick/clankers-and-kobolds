package config

import (
	"log"
	"os"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

type Config struct {
	Port            string
	DatabaseURL     string
	LLMProvider     string
	LLMModel        string
	OpenAIKey       string
	AnthropicKey    string
	GoogleKey       string
	DeepSeekKey     string
	BedrockEnabled  bool
	OllamaURL       string
	ModelConfigPath string

	// Decision engine (decision-engine-jev.md)
	JevAPIKey          string
	JevModel           string
	JevBaseURL         string
	DecisionEngine     string // "jev" or "legacy"; default jev when JevAPIKey is set
	DecisionPolicyPath string
}

func Load() Config {
	return Config{
		Port:               getEnv("API_PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "postgres://referee:referee@localhost:5432/referee_loop?sslmode=disable"),
		LLMProvider:        os.Getenv("LLM_PROVIDER"),
		LLMModel:           os.Getenv("LLM_MODEL"),
		OpenAIKey:          os.Getenv("OPENAI_API_KEY"),
		AnthropicKey:       os.Getenv("ANTHROPIC_API_KEY"),
		GoogleKey:          os.Getenv("GOOGLE_API_KEY"),
		DeepSeekKey:        os.Getenv("DEEPSEEK_API_KEY"),
		BedrockEnabled:     os.Getenv("BEDROCK_API_KEY") != "" || os.Getenv("AWS_ACCESS_KEY_ID") != "",
		OllamaURL:          getEnv("OLLAMA_URL", "http://localhost:11434"),
		ModelConfigPath:    getEnv("MODEL_CONFIG_PATH", "config/models.yaml"),
		JevAPIKey:          os.Getenv("JEV_API_KEY"),
		JevModel:           getEnv("JEV_MODEL", "jev-1.16.0"),
		JevBaseURL:         getEnv("JEV_BASE_URL", "https://api.typesafe.ai"),
		DecisionEngine:     decisionEngine(),
		DecisionPolicyPath: getEnv("DECISION_POLICY_PATH", "config/decision.yaml"),
	}
}

// decisionEngine reads DECISION_ENGINE, defaulting to "jev" when a Jev key
// is present and "legacy" otherwise. Unrecognized values get the default.
func decisionEngine() string {
	switch v := strings.ToLower(strings.TrimSpace(os.Getenv("DECISION_ENGINE"))); v {
	case "jev", "legacy":
		return v
	case "":
	default:
		log.Printf("WARNING: unknown DECISION_ENGINE %q (want jev or legacy), using the default", v)
	}
	if os.Getenv("JEV_API_KEY") != "" {
		return "jev"
	}
	return "legacy"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// LoadModelRoutes reads model routing config from a YAML file.
// Returns nil routes (all use cases go to fallback) if the file doesn't exist.
func LoadModelRoutes(path string) (map[llm.ModelUseCase]llm.RouteConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return llm.ParseRoutesYAML(data)
}
