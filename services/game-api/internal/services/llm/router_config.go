package llm

import (
	"fmt"

	"github.com/goccy/go-yaml"
)

// NewDefaultRouter creates a router that sends every use case to the given
// provider. This is the backward-compatible path: existing code that used a
// single Provider now gets a ModelRouter that behaves identically.
func NewDefaultRouter(provider Provider) ModelRouter {
	return NewModelRouter(nil, nil, provider)
}

// AllUseCases returns every defined ModelUseCase for iteration.
func AllUseCases() []ModelUseCase {
	return []ModelUseCase{
		UseIntent,
		UseDMInquiry,
		UseAdjudication,
		UseNarration,
		UseNPCDialogue,
		UseExpansion,
		UseSummary,
		UseCritic,
		UseEmbedding,
	}
}

// yamlRoutesFile matches the YAML file structure from the spec.
type yamlRoutesFile struct {
	Models map[string]yamlRoute `yaml:"models"`
}

type yamlRoute struct {
	Primary        string  `yaml:"primary"`
	Fallback       string  `yaml:"fallback"`
	SecondFallback string  `yaml:"second_fallback"`
	MaxCostUSD     float64 `yaml:"max_cost_usd"`
}

// ParseRoutesYAML parses a models.yaml config into the router's route map.
func ParseRoutesYAML(data []byte) (map[ModelUseCase]RouteConfig, error) {
	var file yamlRoutesFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse model routes YAML: %w", err)
	}
	if len(file.Models) == 0 {
		return nil, nil
	}

	routes := make(map[ModelUseCase]RouteConfig, len(file.Models))
	for key, yr := range file.Models {
		routes[ModelUseCase(key)] = RouteConfig{
			Primary:        yr.Primary,
			Fallback:       yr.Fallback,
			SecondFallback: yr.SecondFallback,
			MaxCostUSD:     yr.MaxCostUSD,
		}
	}
	return routes, nil
}
