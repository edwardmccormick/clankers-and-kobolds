package turn

import (
	"fmt"
	"strings"

	"github.com/tedmccormick/referee-loop/services/game-api/internal/domain"
)

type TurnContext struct {
	Campaign       *domain.Campaign
	Character      *domain.PlayerCharacter
	Scene          *domain.Scene
	Request        domain.SubmitTurnRequest
	RecentMessages []domain.GameMessage
	Memories       []domain.MemoryEntry
	Complexity     domain.TurnComplexity
}

func (tc *TurnContext) SceneSummary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Scene: %s\n", tc.Scene.Title)
	fmt.Fprintf(&b, "Summary: %s\n", tc.Scene.Summary)

	zone := tc.CurrentZone()
	if zone != nil {
		fmt.Fprintf(&b, "Player tactical position: %s — %s\n", zone.Name, zone.Description)
	} else {
		b.WriteString("Player tactical position: general (no specific position)\n")
	}

	if len(tc.Scene.Zones) > 0 {
		b.WriteString("Known tactical positions in this scene: ")
		names := make([]string, len(tc.Scene.Zones))
		for i, z := range tc.Scene.Zones {
			names[i] = fmt.Sprintf("%s (%s)", z.Name, z.ID)
		}
		b.WriteString(strings.Join(names, ", "))
		b.WriteString("\n")
	}

	return b.String()
}

func (tc *TurnContext) EntityList() string {
	var b strings.Builder
	for _, e := range tc.Scene.Entities {
		if !e.Visible || !e.KnownToPlayer {
			continue
		}
		pos := "general"
		if e.CurrentZoneID != "" {
			pos = e.CurrentZoneID
		}
		fmt.Fprintf(&b, "- %s (id: %s, kind: %s, disposition: %s, position: %s)\n",
			e.Name, e.ID, e.Kind, e.Disposition, pos)
	}
	return b.String()
}

func (tc *TurnContext) ObjectList() string {
	var b strings.Builder
	for _, o := range tc.Scene.Objects {
		tags := strings.Join(o.Tags, ", ")
		fmt.Fprintf(&b, "- %s (id: %s, tags: [%s])\n",
			o.Name, o.ID, tags)
	}
	return b.String()
}

func (tc *TurnContext) CharacterSummary() string {
	c := tc.Character
	var b strings.Builder
	fmt.Fprintf(&b, "Character: %s (%s %s, Level %d)\n", c.Name, c.Ancestry, c.ClassName, c.Level)
	fmt.Fprintf(&b, "HP: %d/%d, AC: %d\n", c.HP.Current, c.HP.Max, c.ArmorClass)
	fmt.Fprintf(&b, "STR %d, DEX %d, CON %d, INT %d, WIS %d, CHA %d\n",
		c.Attributes.Strength, c.Attributes.Dexterity, c.Attributes.Constitution,
		c.Attributes.Intelligence, c.Attributes.Wisdom, c.Attributes.Charisma)

	if len(c.Skills) > 0 {
		b.WriteString("Skills: ")
		skills := make([]string, 0, len(c.Skills))
		for name, bonus := range c.Skills {
			skills = append(skills, fmt.Sprintf("%s +%d", name, bonus))
		}
		b.WriteString(strings.Join(skills, ", "))
		b.WriteString("\n")
	}

	equipped := make([]string, 0)
	for _, item := range c.Equipment {
		if item.Equipped {
			equipped = append(equipped, item.Name)
		}
	}
	if len(equipped) > 0 {
		fmt.Fprintf(&b, "Equipped: %s\n", strings.Join(equipped, ", "))
	}

	return b.String()
}

func (tc *TurnContext) CurrentZone() *domain.SceneZone {
	for i := range tc.Scene.Zones {
		if tc.Scene.Zones[i].ID == tc.Character.Position.ZoneID {
			return &tc.Scene.Zones[i]
		}
	}
	return nil
}

func (tc *TurnContext) RecentHistory() string {
	if len(tc.RecentMessages) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Recent conversation:\n")
	for _, m := range tc.RecentMessages {
		if m.Visibility == domain.VisibilityGMDebug {
			continue
		}
		name := string(m.Speaker)
		if m.SpeakerName != "" {
			name = m.SpeakerName
		}
		fmt.Fprintf(&b, "[%s] %s\n", name, m.Content)
	}
	return b.String()
}

func (tc *TurnContext) MemorySummary() string {
	if len(tc.Memories) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Known facts:\n")
	for _, m := range tc.Memories {
		fmt.Fprintf(&b, "- [%s] %s\n", m.Type, m.Content)
	}
	return b.String()
}
