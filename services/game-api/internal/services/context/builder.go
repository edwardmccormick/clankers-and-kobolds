package context

import (
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type ContextBuilder struct {
	maxTokenBudget int
	sections       []section
}

type section struct {
	label    string
	content  string
	priority int // lower = kept first on truncation
}

func NewBuilder(maxTokenBudget int) *ContextBuilder {
	if maxTokenBudget <= 0 {
		maxTokenBudget = 4000
	}
	return &ContextBuilder{maxTokenBudget: maxTokenBudget}
}

func (b *ContextBuilder) AddScene(scene *domain.Scene) *ContextBuilder {
	if scene == nil {
		return b
	}
	var s strings.Builder
	fmt.Fprintf(&s, "Scene: %s\n%s\n", scene.Title, scene.Summary)

	if scene.SensoryDescription.Sight != nil {
		fmt.Fprintf(&s, "You see: %s\n", strings.Join(scene.SensoryDescription.Sight, "; "))
	}
	if scene.SensoryDescription.Sound != nil {
		fmt.Fprintf(&s, "You hear: %s\n", strings.Join(scene.SensoryDescription.Sound, "; "))
	}
	if scene.SensoryDescription.Atmosphere != nil {
		fmt.Fprintf(&s, "Atmosphere: %s\n", strings.Join(scene.SensoryDescription.Atmosphere, "; "))
	}

	b.sections = append(b.sections, section{label: "scene", content: s.String(), priority: 1})
	return b
}

func (b *ContextBuilder) AddCharacter(char *domain.PlayerCharacter) *ContextBuilder {
	if char == nil {
		return b
	}
	var s strings.Builder
	fmt.Fprintf(&s, "Character: %s (%s %s, Level %d)\n", char.Name, char.Ancestry, char.ClassName, char.Level)
	fmt.Fprintf(&s, "HP: %d/%d, AC: %d\n", char.HP.Current, char.HP.Max, char.ArmorClass)

	b.sections = append(b.sections, section{label: "character", content: s.String(), priority: 2})
	return b
}

func (b *ContextBuilder) AddEntities(entities []domain.Entity) *ContextBuilder {
	var visible []domain.Entity
	for _, e := range entities {
		if e.Visible && e.KnownToPlayer {
			visible = append(visible, e)
		}
	}
	if len(visible) == 0 {
		return b
	}
	var s strings.Builder
	s.WriteString("Entities present:\n")
	for _, e := range visible {
		fmt.Fprintf(&s, "- %s (%s, %s)\n", e.Name, e.Kind, e.Disposition)
	}
	b.sections = append(b.sections, section{label: "entities", content: s.String(), priority: 3})
	return b
}

func (b *ContextBuilder) AddContracts(contracts []domain.DMContract) *ContextBuilder {
	if len(contracts) == 0 {
		return b
	}
	var s strings.Builder
	s.WriteString("Active DM contracts:\n")
	for _, c := range contracts {
		fmt.Fprintf(&s, "- %s (expires: %s)\n", c.Scope, c.ExpiresOn)
	}
	b.sections = append(b.sections, section{label: "contracts", content: s.String(), priority: 4})
	return b
}

func (b *ContextBuilder) AddRecentMessages(messages []domain.GameMessage, maxMessages int) *ContextBuilder {
	if len(messages) == 0 {
		return b
	}
	start := 0
	if len(messages) > maxMessages {
		start = len(messages) - maxMessages
	}
	recent := messages[start:]

	var s strings.Builder
	s.WriteString("Recent conversation:\n")
	for _, m := range recent {
		if m.Visibility == domain.VisibilityGMDebug {
			continue
		}
		name := string(m.Speaker)
		if m.SpeakerName != "" {
			name = m.SpeakerName
		}
		fmt.Fprintf(&s, "[%s] %s\n", name, m.Content)
	}
	b.sections = append(b.sections, section{label: "history", content: s.String(), priority: 5})
	return b
}

func (b *ContextBuilder) AddMemories(memories []domain.MemoryEntry) *ContextBuilder {
	if len(memories) == 0 {
		return b
	}
	var s strings.Builder
	s.WriteString("Known facts:\n")
	for _, m := range memories {
		fmt.Fprintf(&s, "- [%s] %s\n", m.Type, m.Content)
	}
	b.sections = append(b.sections, section{label: "memories", content: s.String(), priority: 6})
	return b
}

func (b *ContextBuilder) AddCustom(label, content string, priority int) *ContextBuilder {
	if content == "" {
		return b
	}
	b.sections = append(b.sections, section{label: label, content: content, priority: priority})
	return b
}

func (b *ContextBuilder) Build() string {
	estimatedTokens := 0
	var result []string

	for _, s := range b.sections {
		sectionTokens := estimateTokens(s.content)
		if estimatedTokens+sectionTokens > b.maxTokenBudget {
			remaining := b.maxTokenBudget - estimatedTokens
			if remaining > 10 {
				truncated := truncateToTokens(s.content, remaining)
				result = append(result, truncated)
			}
			break
		}
		result = append(result, s.content)
		estimatedTokens += sectionTokens
	}

	return strings.Join(result, "\n")
}

func estimateTokens(s string) int {
	return len(s) / 4
}

func truncateToTokens(s string, maxTokens int) string {
	maxChars := maxTokens * 4
	if len(s) <= maxChars {
		return s
	}
	return s[:maxChars] + "\n[...truncated]"
}
