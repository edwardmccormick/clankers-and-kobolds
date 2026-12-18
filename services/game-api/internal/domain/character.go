package domain

import "errors"

type PlayerCharacter struct {
	ID         string            `json:"id"`
	CampaignID string            `json:"campaignId"`
	Name       string            `json:"name"`
	Backstory  string            `json:"backstory,omitempty"`
	Ancestry   string            `json:"ancestry,omitempty"`
	ClassName  string            `json:"className,omitempty"`
	Level      int               `json:"level"`
	HP         HitPoints         `json:"hp"`
	ArmorClass int               `json:"armorClass"`
	Attributes Attributes        `json:"attributes"`
	Skills     map[string]int    `json:"skills"`
	Equipment  []EquipmentItem   `json:"equipment"`
	Conditions []Condition       `json:"conditions"`
	Position   CharacterPosition `json:"position"`
}

type HitPoints struct {
	Current int `json:"current"`
	Max     int `json:"max"`
}

type Attributes struct {
	Strength     int `json:"strength"`
	Dexterity    int `json:"dexterity"`
	Constitution int `json:"constitution"`
	Intelligence int `json:"intelligence"`
	Wisdom       int `json:"wisdom"`
	Charisma     int `json:"charisma"`
}

type CharacterPosition struct {
	SceneID string `json:"sceneId"`
	ZoneID  string `json:"zoneId"`
}

type EquipmentItem struct {
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Equipped bool     `json:"equipped"`
}

type Condition struct {
	Name     string `json:"name"`
	Source   string `json:"source,omitempty"`
	Duration int    `json:"duration,omitempty"`
}

// ErrSceneChanged means the player's screen is out of date: the character has
// been moved since, for example by someone restarting the adventure.
var ErrSceneChanged = errors.New("your character is no longer in that scene")

// CheckScene refuses to act in a scene the character isn't in. Characters
// that were never placed in a scene may act anywhere.
func (c *PlayerCharacter) CheckScene(sceneID string) error {
	if c.Position.SceneID != "" && c.Position.SceneID != sceneID {
		return ErrSceneChanged
	}
	return nil
}
