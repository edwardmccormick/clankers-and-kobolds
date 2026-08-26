package adventuregen

import (
	"context"
	"fmt"
	"log"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
	"github.com/tedmccormick/referee-loop/services/game-api/internal/services/llm"
)

const maxBatchRetries = 2

type Pipeline struct {
	router llm.ModelRouter
}

func NewPipeline(router llm.ModelRouter) *Pipeline {
	return &Pipeline{router: router}
}

func (p *Pipeline) Run(ctx context.Context, userPrompt string, onProgress func(ProgressEvent)) (*domain.Module, error) {
	if onProgress == nil {
		onProgress = func(ProgressEvent) {}
	}

	onProgress(ProgressEvent{Stage: "planning", Message: "Designing your adventure...", Progress: 5})

	plan, err := planAdventure(ctx, p.router, userPrompt)
	if err != nil {
		onProgress(ProgressEvent{Stage: "error", Message: fmt.Sprintf("Planning failed: %v", err)})
		return nil, fmt.Errorf("planning: %w", err)
	}

	onProgress(ProgressEvent{
		Stage:    "planning",
		Message:  fmt.Sprintf("Planned %d scenes in %d batches", len(plan.Scenes), len(plan.Batches)),
		Progress: 20,
	})

	totalBatches := len(plan.Batches)
	var allScenes []domain.ModuleScene

	for i, batch := range plan.Batches {
		onProgress(ProgressEvent{
			Stage:      "building",
			Message:    fmt.Sprintf("Building scenes: %v", batch.SceneSlugs),
			Progress:   20 + (70 * i / totalBatches),
			BatchIdx:   i + 1,
			BatchTotal: totalBatches,
		})

		var result *BuilderOutput
		var buildErr error
		for attempt := range maxBatchRetries + 1 {
			result, buildErr = buildScenes(ctx, p.router, batch, plan.Scenes, plan.Campaign.Title, string(plan.Campaign.Genre))
			if buildErr == nil {
				break
			}
			if attempt < maxBatchRetries {
				log.Printf("batch %d attempt %d failed: %v — retrying", i+1, attempt+1, buildErr)
				onProgress(ProgressEvent{
					Stage:      "building",
					Message:    fmt.Sprintf("Batch %d failed (%v), retrying...", i+1, buildErr),
					Progress:   20 + (70 * i / totalBatches),
					BatchIdx:   i + 1,
					BatchTotal: totalBatches,
				})
			}
		}
		if buildErr != nil {
			onProgress(ProgressEvent{Stage: "error", Message: fmt.Sprintf("Building batch %d failed after %d attempts: %v", i+1, maxBatchRetries+1, buildErr)})
			return nil, fmt.Errorf("building batch %d (%v): %w", i+1, batch.SceneSlugs, buildErr)
		}

		allScenes = append(allScenes, result.Scenes...)
	}

	onProgress(ProgressEvent{Stage: "assembling", Message: "Assembling module...", Progress: 90})

	mod := assembleModule(plan, allScenes)

	onProgress(ProgressEvent{
		Stage:    "done",
		Message:  fmt.Sprintf("Generated %q with %d scenes and %d characters", mod.Campaign.Title, len(mod.Scenes), len(mod.CharacterTemplates)),
		Progress: 100,
	})

	return mod, nil
}
