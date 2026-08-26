package domain

type NarrationVerbosity string

const (
	VerbosityTerse    NarrationVerbosity = "terse"
	VerbosityBalanced NarrationVerbosity = "balanced"
	VerbosityRich     NarrationVerbosity = "rich"
)

func VerbosityHint(v NarrationVerbosity) string {
	switch v {
	case VerbosityTerse:
		return "Keep narration concise — 1-2 sentences max. Focus on action outcomes, skip atmospheric detail."
	case VerbosityRich:
		return "Write vivid, immersive narration with sensory detail, character reactions, and atmosphere. 3-5 sentences."
	default:
		return "Write clear narration that balances action and atmosphere. 2-3 sentences."
	}
}
