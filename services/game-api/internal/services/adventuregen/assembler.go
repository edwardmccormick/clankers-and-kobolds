package adventuregen

import "github.com/tedmccormick/referee-loop/services/game-api/internal/domain"

func assembleModule(plan *PlannerOutput, builtScenes []domain.ModuleScene) *domain.Module {
	sceneMap := make(map[string]domain.ModuleScene)
	for _, s := range builtScenes {
		sceneMap[s.Slug] = s
	}

	var scenes []domain.ModuleScene
	for _, brief := range plan.Scenes {
		if s, ok := sceneMap[brief.Slug]; ok {
			scenes = append(scenes, s)
		}
	}

	sceneSlugs := make(map[string]bool)
	for _, s := range scenes {
		sceneSlugs[s.Slug] = true
	}

	for i, s := range scenes {
		var validExits []domain.ModuleExit
		for _, ex := range s.Exits {
			if ex.TargetScene == "" || sceneSlugs[ex.TargetScene] {
				validExits = append(validExits, ex)
			}
		}
		scenes[i].Exits = validExits
	}

	for i := range scenes {
		if scenes[i].Exits == nil {
			scenes[i].Exits = []domain.ModuleExit{}
		}
		if scenes[i].Clocks == nil {
			scenes[i].Clocks = []domain.ModuleClock{}
		}
		if scenes[i].HiddenFacts == nil {
			scenes[i].HiddenFacts = []domain.ModuleHiddenFact{}
		}
		if scenes[i].VisibleFacts == nil {
			scenes[i].VisibleFacts = []string{}
		}
		if scenes[i].Zones == nil {
			scenes[i].Zones = []domain.ModuleZone{}
		}
		if scenes[i].Entities == nil {
			scenes[i].Entities = []domain.ModuleEntity{}
		}
		if scenes[i].Objects == nil {
			scenes[i].Objects = []domain.ModuleObject{}
		}
		for j := range scenes[i].Entities {
			if scenes[i].Entities[j].Conditions == nil {
				scenes[i].Entities[j].Conditions = []domain.Condition{}
			}
		}
	}

	chars := buildCharacterTemplates(plan.Characters)

	return &domain.Module{
		Schema:             "referee-loop-module-v1",
		Slug:               plan.Slug,
		Campaign:           plan.Campaign,
		CharacterTemplates: chars,
		Scenes:             scenes,
	}
}

func buildCharacterTemplates(briefs []CharacterBrief) []domain.CharacterTemplate {
	templates := make([]domain.CharacterTemplate, 0, len(briefs))
	for _, b := range briefs {
		hp := classBaseHP(b.ClassName, b.Level)
		ac := classBaseAC(b.ClassName)
		attrs := classBaseAttributes(b.ClassName)

		templates = append(templates, domain.CharacterTemplate{
			Slug:          b.Slug,
			Name:          b.Name,
			Ancestry:      b.Ancestry,
			ClassName:     b.ClassName,
			Level:         b.Level,
			HP:            domain.HitPoints{Current: hp, Max: hp},
			ArmorClass:    ac,
			Attributes:    attrs,
			Skills:        classBaseSkills(b.ClassName),
			Equipment:     classBaseEquipment(b.ClassName),
			StartingScene: b.StartingScene,
			StartingZone:  "",
		})
	}
	return templates
}

func classBaseHP(class string, level int) int {
	baseHP := map[string]int{
		"Fighter": 12, "Barbarian": 14, "Paladin": 12,
		"Rogue": 10, "Ranger": 12, "Monk": 10,
		"Wizard": 8, "Sorcerer": 8, "Warlock": 10,
		"Cleric": 10, "Druid": 10, "Bard": 10,
	}
	base, ok := baseHP[class]
	if !ok {
		base = 10
	}
	return base + (level-1)*(base/2+1)
}

func classBaseAC(class string) int {
	ac := map[string]int{
		"Fighter": 16, "Barbarian": 14, "Paladin": 18,
		"Rogue": 14, "Ranger": 15, "Monk": 14,
		"Wizard": 12, "Sorcerer": 12, "Warlock": 13,
		"Cleric": 16, "Druid": 13, "Bard": 14,
	}
	if v, ok := ac[class]; ok {
		return v
	}
	return 12
}

func classBaseAttributes(class string) domain.Attributes {
	defaults := map[string]domain.Attributes{
		"Fighter":   {Strength: 16, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 10},
		"Rogue":     {Strength: 10, Dexterity: 16, Constitution: 12, Intelligence: 14, Wisdom: 11, Charisma: 13},
		"Wizard":    {Strength: 8, Dexterity: 12, Constitution: 12, Intelligence: 16, Wisdom: 13, Charisma: 10},
		"Cleric":    {Strength: 14, Dexterity: 10, Constitution: 14, Intelligence: 10, Wisdom: 16, Charisma: 12},
		"Ranger":    {Strength: 12, Dexterity: 16, Constitution: 12, Intelligence: 12, Wisdom: 14, Charisma: 10},
		"Barbarian": {Strength: 16, Dexterity: 14, Constitution: 16, Intelligence: 8, Wisdom: 10, Charisma: 10},
		"Paladin":   {Strength: 16, Dexterity: 10, Constitution: 14, Intelligence: 10, Wisdom: 12, Charisma: 14},
		"Bard":      {Strength: 10, Dexterity: 14, Constitution: 12, Intelligence: 12, Wisdom: 10, Charisma: 16},
		"Warlock":   {Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 12, Wisdom: 10, Charisma: 16},
		"Sorcerer":  {Strength: 8, Dexterity: 12, Constitution: 14, Intelligence: 10, Wisdom: 10, Charisma: 16},
		"Monk":      {Strength: 12, Dexterity: 16, Constitution: 12, Intelligence: 10, Wisdom: 14, Charisma: 10},
		"Druid":     {Strength: 10, Dexterity: 12, Constitution: 14, Intelligence: 12, Wisdom: 16, Charisma: 10},
	}
	if a, ok := defaults[class]; ok {
		return a
	}
	return domain.Attributes{Strength: 10, Dexterity: 10, Constitution: 10, Intelligence: 10, Wisdom: 10, Charisma: 10}
}

func classBaseSkills(class string) map[string]int {
	defaults := map[string]map[string]int{
		"Fighter":   {"athletics": 5, "intimidation": 2, "perception": 2},
		"Rogue":     {"stealth": 5, "perception": 3, "investigation": 4, "deception": 3, "sleight_of_hand": 3},
		"Wizard":    {"arcana": 5, "history": 3, "investigation": 3},
		"Cleric":    {"religion": 4, "medicine": 4, "insight": 3},
		"Ranger":    {"survival": 4, "perception": 4, "stealth": 3, "nature": 2},
		"Barbarian": {"athletics": 5, "intimidation": 3, "survival": 2},
		"Paladin":   {"athletics": 3, "persuasion": 4, "religion": 2},
		"Bard":      {"performance": 5, "persuasion": 4, "deception": 3, "insight": 2},
		"Warlock":   {"arcana": 3, "deception": 4, "intimidation": 3},
		"Sorcerer":  {"arcana": 4, "persuasion": 3, "insight": 2},
		"Monk":      {"acrobatics": 4, "stealth": 3, "insight": 3},
		"Druid":     {"nature": 5, "survival": 4, "perception": 3},
	}
	if s, ok := defaults[class]; ok {
		return s
	}
	return map[string]int{}
}

func classBaseEquipment(class string) []domain.EquipmentItem {
	defaults := map[string][]domain.EquipmentItem{
		"Fighter": {
			{Name: "Longsword", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Shield", Tags: []string{"armor", "shield"}, Equipped: true},
			{Name: "Chain mail", Tags: []string{"armor", "heavy"}, Equipped: true},
			{Name: "Healing potion", Tags: []string{"consumable", "healing"}, Equipped: false},
		},
		"Rogue": {
			{Name: "Short sword", Tags: []string{"weapon", "melee", "finesse"}, Equipped: true},
			{Name: "Dagger", Tags: []string{"weapon", "melee", "thrown", "finesse"}, Equipped: true},
			{Name: "Leather armor", Tags: []string{"armor", "light"}, Equipped: true},
			{Name: "Thieves' tools", Tags: []string{"tool", "lockpicking"}, Equipped: false},
		},
		"Wizard": {
			{Name: "Quarterstaff", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Spellbook", Tags: []string{"arcane_focus"}, Equipped: true},
			{Name: "Robes", Tags: []string{"armor", "cloth"}, Equipped: true},
		},
		"Cleric": {
			{Name: "Mace", Tags: []string{"weapon", "melee"}, Equipped: true},
			{Name: "Shield", Tags: []string{"armor", "shield"}, Equipped: true},
			{Name: "Scale mail", Tags: []string{"armor", "medium"}, Equipped: true},
			{Name: "Holy symbol", Tags: []string{"divine_focus"}, Equipped: true},
		},
	}
	if e, ok := defaults[class]; ok {
		return e
	}
	return []domain.EquipmentItem{
		{Name: "Short sword", Tags: []string{"weapon", "melee"}, Equipped: true},
		{Name: "Leather armor", Tags: []string{"armor", "light"}, Equipped: true},
	}
}
