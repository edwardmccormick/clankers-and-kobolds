-- +goose Up

-- Campaign
INSERT INTO campaigns (id, title, genre, ruleset, strictness, tone, table_config) VALUES (
  'camp_chapel_001',
  'The Chapel Under Blackpine Hill',
  'fantasy',
  'mvp_fantasy',
  'balanced',
  '{"grit": 6, "humor": 3, "lethality": 5, "heroism": 7}',
  '{"violence": "standard", "puzzleDiff": "medium", "failureStyle": "consequential", "npcVerbosity": "natural"}'
);

-- Player Character: Kael Thorn
INSERT INTO characters (id, campaign_id, name, ancestry, class_name, level, hp_current, hp_max, armor_class, attributes, skills, equipment, conditions, scene_id, zone_id) VALUES (
  'char_kael_001',
  'camp_chapel_001',
  'Kael Thorn',
  'Human',
  'Rogue',
  3,
  22, 22,
  15,
  '{"strength": 10, "dexterity": 16, "constitution": 12, "intelligence": 14, "wisdom": 11, "charisma": 13}',
  '{"athletics": 0, "stealth": 5, "perception": 3, "investigation": 4, "persuasion": 2, "deception": 3, "intimidation": 1, "lore": 2}',
  '[
    {"name": "Short sword", "tags": ["weapon", "melee", "finesse"], "equipped": true},
    {"name": "Dagger", "tags": ["weapon", "melee", "thrown", "finesse"], "equipped": true},
    {"name": "Leather armor", "tags": ["armor", "light"], "equipped": true},
    {"name": "Lantern", "tags": ["light", "tool"], "equipped": true},
    {"name": "Thieves'' tools", "tags": ["tool", "lockpicking"], "equipped": false},
    {"name": "Rope (50 ft)", "tags": ["utility"], "equipped": false},
    {"name": "Healing potion", "tags": ["consumable", "healing"], "equipped": false}
  ]',
  '[]',
  'scene_chapel_001',
  ''
);

-- Scene 1: Ruined Chapel
INSERT INTO scenes (id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts) VALUES (
  'scene_chapel_001',
  'camp_chapel_001',
  'Ruined Chapel',
  'A crumbling stone chapel atop Blackpine Hill, its roof partially collapsed. Rain pours through gaps in the timber. The nave is cluttered with broken pews and fallen beams.',
  '{"sight": ["Broken stained-glass fragments glitter on the wet floor", "A cracked stone altar beneath a collapsed window", "Rain drips steadily from holes in the roof"], "sound": ["Rain drumming on stone", "Wind whistling through broken windows", "Occasional creak of stressed timber"], "smell": ["Wet stone and old wood", "Faint incense from decades past", "Something animal from below"], "atmosphere": ["Melancholy", "Sheltered but not safe", "Echoes of former sanctity"]}',
  '[
    {"direction": "Down", "targetSceneId": "scene_crypt_stairs_001", "description": "Narrow stone stairs descending into darkness behind the altar", "locked": false},
    {"direction": "West", "targetSceneId": "", "description": "Chapel doors leading outside into the storm", "locked": false}
  ]',
  '[
    {"id": "clock_crypt_thing", "name": "Crypt Thing Awakens", "current": 0, "max": 6, "visible": false, "triggerDescription": "When the clock fills, the crypt thing stirs and begins hunting intruders"}
  ]',
  '[
    {"id": "hf_halven_brother", "content": "Sister Halven''s brother disappeared in the crypt three weeks ago. She has not told anyone.", "revealCondition": "Player succeeds on Insight DC 14 while speaking with Halven about the crypt, or finds the brother''s journal in the Bone Hall", "revealed": false},
    {"id": "hf_reliquary_prayer", "content": "The reliquary can only be opened by reciting the Prayer of Saint Maren. Sister Halven knows it but is too afraid to descend.", "revealCondition": "Player earns Halven''s trust (disposition friendly or loyal) and asks about the reliquary or the saint", "revealed": false}
  ]',
  '["This chapel was dedicated to Saint Maren, patron of the lost", "The crypt below was sealed decades ago", "Two armed strangers arrived shortly before you"]'
);

-- Scene 2: Crypt Stairs
INSERT INTO scenes (id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts) VALUES (
  'scene_crypt_stairs_001',
  'camp_chapel_001',
  'Crypt Stairs',
  'A narrow spiral staircase carved into the rock beneath the chapel. The air grows colder with each step. Water trickles down the walls.',
  '{"sight": ["Worn stone steps spiraling downward", "Water stains and moss on the walls", "Faint scratches in the stone"], "sound": ["Dripping water echoing below", "Your own footsteps amplified", "Something scraping far below"], "smell": ["Damp earth", "Cold stone", "A hint of decay"], "atmosphere": ["Claustrophobic", "Descending into the unknown"]}',
  '[
    {"direction": "Up", "targetSceneId": "scene_chapel_001", "description": "Back up to the chapel", "locked": false},
    {"direction": "Down", "targetSceneId": "scene_reliquary_001", "description": "Into the flooded reliquary", "locked": false}
  ]',
  '[]',
  '[
    {"id": "hf_trap_tripwire", "content": "A thin wire is stretched across the third-to-last step, connected to a crossbow mechanism in the wall.", "revealCondition": "Perception DC 13 or Investigation DC 12 while descending carefully", "revealed": false}
  ]',
  '["The stairs are old but structurally sound", "Scratches on the walls look recent"]'
);

-- Scene 3: Flooded Reliquary
INSERT INTO scenes (id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts) VALUES (
  'scene_reliquary_001',
  'camp_chapel_001',
  'Flooded Reliquary',
  'A low-ceilinged chamber half-filled with dark, cold water. Stone shelves line the walls, holding corroded reliquaries and shattered urns. A sealed iron door stands at the far end.',
  '{"sight": ["Dark water reflecting your lantern light", "Stone shelves with corroded metal containers", "A sealed iron door with a heavy lock"], "sound": ["Water lapping against stone", "Occasional bubble from below the surface"], "smell": ["Stagnant water", "Rust and mineral deposits"], "atmosphere": ["Submerged and forgotten", "Something watches from the water"]}',
  '[
    {"direction": "Up", "targetSceneId": "scene_crypt_stairs_001", "description": "Back up the crypt stairs", "locked": false},
    {"direction": "East", "targetSceneId": "scene_bone_hall_001", "description": "Through the sealed iron door", "locked": true}
  ]',
  '[]',
  '[
    {"id": "hf_ghoul_water", "content": "A crypt ghoul lurks beneath the water in the flooded section, waiting to drag prey under.", "revealCondition": "Perception DC 15 while in the flooded zone, or the ghoul attacks when a player enters the water", "revealed": false}
  ]',
  '["The water is knee-deep and freezing cold", "The iron door has a heavy lock but no visible keyhole — only a recessed symbol of a saint"]'
);

-- Scene 4: Bone Hall
INSERT INTO scenes (id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts) VALUES (
  'scene_bone_hall_001',
  'camp_chapel_001',
  'Bone Hall',
  'A long corridor lined with alcoves, each holding carefully arranged skeletal remains. The bones are old, but the arrangement is deliberate — these were honored dead.',
  '{"sight": ["Rows of skeletal remains in wall alcoves", "Faded painted symbols above each alcove", "A leather-bound journal on the floor near one alcove"], "sound": ["Absolute silence", "Your breath echoing"], "smell": ["Dry dust", "Old bone", "Faint leather"], "atmosphere": ["Reverent", "A place of rest disturbed"]}',
  '[
    {"direction": "West", "targetSceneId": "scene_reliquary_001", "description": "Back to the flooded reliquary", "locked": false},
    {"direction": "East", "targetSceneId": "scene_tomb_001", "description": "Into the sealed saint''s tomb", "locked": false}
  ]',
  '[]',
  '[
    {"id": "hf_brother_journal", "content": "The journal belongs to Brother Halven (Sister Halven''s brother). His last entry describes hearing singing from the tomb and feeling compelled to open it.", "revealCondition": "Player picks up or examines the journal", "revealed": false}
  ]',
  '["The bones are arranged with care — these were honored dead", "A small leather journal lies near one of the alcoves"]'
);

-- Scene 5: Sealed Saint's Tomb
INSERT INTO scenes (id, campaign_id, title, summary, sensory, exits, clocks, hidden_facts, visible_facts) VALUES (
  'scene_tomb_001',
  'camp_chapel_001',
  'Sealed Saint''s Tomb',
  'A circular chamber dominated by a stone sarcophagus carved with the likeness of a serene woman — Saint Maren. The air is warmer here, and a faint light emanates from cracks in the sarcophagus lid.',
  '{"sight": ["A carved stone sarcophagus with a serene face", "Faint golden light seeping from cracks in the lid", "Symbols of protection carved into the floor"], "sound": ["A low hum, barely audible", "Something like distant singing"], "smell": ["Clean air, impossibly fresh", "A hint of flowers"], "atmosphere": ["Sacred", "Powerful", "Something is contained here"]}',
  '[
    {"direction": "West", "targetSceneId": "scene_bone_hall_001", "description": "Back to the Bone Hall", "locked": false}
  ]',
  '[]',
  '[]',
  '["The sarcophagus lid is sealed with wax and prayer strips", "The light from within pulses gently like breathing", "The protective symbols on the floor are unbroken"]'
);

-- Tactical zones for Scene 1: Ruined Chapel
-- These are combat positions, not sub-locations. Players start with no zone.
INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags) VALUES
  ('zone_chapel_pews', 'scene_chapel_001', 'Among the Pews', 'Partial cover behind broken pews. Cluttered ground limits movement.', '["zone_chapel_altar", "zone_chapel_entrance"]', '["cover", "cluttered"]'),
  ('zone_chapel_altar', 'scene_chapel_001', 'Behind the Altar', 'Heavy stone altar provides solid cover from ranged attacks.', '["zone_chapel_pews"]', '["cover", "elevated"]'),
  ('zone_chapel_entrance', 'scene_chapel_001', 'Near the Doors', 'Open ground near the main entrance. Exposed but easy to retreat from.', '["zone_chapel_pews"]', '["exposed"]');

-- Tactical zones for Scene 2: Crypt Stairs
INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags) VALUES
  ('zone_stairs_top', 'scene_crypt_stairs_001', 'Top of Stairs', 'High ground advantage. Can strike down at those below.', '["zone_stairs_bottom"]', '["elevated", "narrow"]'),
  ('zone_stairs_bottom', 'scene_crypt_stairs_001', 'Bottom of Stairs', 'Disadvantaged position — attackers above have high ground.', '["zone_stairs_top"]', '["narrow"]');

-- Tactical zones for Scene 3: Flooded Reliquary
INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags) VALUES
  ('zone_reliquary_dry', 'scene_reliquary_001', 'Dry Ledge', 'Raised stone shelf above the waterline. Stable footing for combat.', '["zone_reliquary_flooded"]', '["elevated"]'),
  ('zone_reliquary_flooded', 'scene_reliquary_001', 'In the Water', 'Knee-deep freezing water. Disadvantage on movement, slippery footing.', '["zone_reliquary_dry"]', '["hazard", "water", "difficult_terrain"]');

-- Tactical zones for Scene 4: Bone Hall
INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags) VALUES
  ('zone_bone_alcove', 'scene_bone_hall_001', 'In an Alcove', 'Recessed niche in the wall. Only one attacker can reach you at a time.', '["zone_bone_center"]', '["narrow", "cover"]'),
  ('zone_bone_center', 'scene_bone_hall_001', 'Open Corridor', 'Center of the passage. No cover but full freedom of movement.', '["zone_bone_alcove"]', '["exposed"]');

-- Tactical zones for Scene 5: Sealed Saint's Tomb
INSERT INTO scene_zones (id, scene_id, name, description, adjacent_zone_ids, tags) VALUES
  ('zone_tomb_entry', 'scene_tomb_001', 'Doorway', 'Narrow entry point. Only one can pass at a time — defensible chokepoint.', '["zone_tomb_center"]', '["narrow", "chokepoint"]'),
  ('zone_tomb_center', 'scene_tomb_001', 'At the Sarcophagus', 'Center of the sacred chamber. The protective symbols on the floor may have effects.', '["zone_tomb_entry"]', '["sacred"]');

-- Entities: NPCs and Enemies
INSERT INTO entities (id, scene_id, name, kind, description, disposition, current_zone_id, stats, hp_current, hp_max, visible, known_to_player, dialogue_style, goals, secrets, conditions, tactics) VALUES
  -- Sister Halven (friendly NPC)
  ('ent_halven', 'scene_chapel_001', 'Sister Halven', 'npc', 'A middle-aged priestess in rain-soaked robes, her hands trembling. She carries a tarnished holy symbol.', 'afraid', '', NULL, NULL, NULL, true, true,
   'Formal but shaken. Short sentences when afraid, longer when she trusts you. References scripture and saints.',
   '["Protect the chapel and its secrets", "Find out what happened below", "Keep the strangers from desecrating the crypt"]',
   '["She knows the old prayer that opens the reliquary", "Her brother disappeared in the crypt three weeks ago"]',
   '[]', NULL),

  -- Wounded village boy (neutral NPC)
  ('ent_boy', 'scene_chapel_001', 'Wounded Village Boy', 'npc', 'A boy of about twelve, pale and shivering, with a bandaged arm. He ran here from the village below.', 'neutral', '', NULL, 5, 8, true, true,
   'Scared, few words. Speaks in fragments. Trusts actions more than words.',
   '["Survive", "Get help for the village"]',
   '[]',
   '[{"name": "wounded", "source": "bandit attack", "duration": 0}]', NULL),

  -- Stranger with red scarf (hostile enemy)
  ('ent_stranger_scarf', 'scene_chapel_001', 'Stranger with Red Scarf', 'enemy', 'A wiry man with a red scarf pulled over his nose. He watches everyone with calculating eyes and keeps one hand near his belt knife.', 'hostile', '',
   '{"ac": 13, "attackBonus": 4, "damageFormula": "1d6+2"}', 14, 14, true, true,
   'Terse and threatening. Uses short, clipped sentences.',
   '["Secure the crypt entrance", "Report back to Lord Veyr"]',
   '["Works for Lord Veyr", "Knows there is something valuable in the tomb"]',
   '[]',
   '{"priority": ["threaten_to_control", "attack_if_threatened", "flee_if_outnumbered"], "morale": 4, "preferredRange": "melee", "behavior": "aggressive"}'),

  -- Stranger with cudgel (hostile enemy)
  ('ent_stranger_cudgel', 'scene_chapel_001', 'Stranger with Cudgel', 'enemy', 'A large, quiet man carrying a heavy wooden cudgel. He follows the red-scarfed man''s lead.', 'hostile', '',
   '{"ac": 12, "attackBonus": 5, "damageFormula": "1d8+3"}', 18, 18, true, true,
   'Near-silent. Grunts and nods. Lets the other one talk.',
   '["Follow orders", "Guard the entrance"]',
   '[]',
   '[]',
   '{"priority": ["attack_nearest", "protect_ally"], "morale": 5, "preferredRange": "melee", "behavior": "defensive"}');

-- Scene Objects
INSERT INTO scene_objects (id, scene_id, name, description, current_zone_id, tags, state, interactions) VALUES
  -- Sealed Iron Door in the Reliquary
  ('obj_iron_door', 'scene_reliquary_001', 'Sealed Iron Door', 'A heavy iron door with no visible keyhole. A recessed symbol of a praying saint is carved into its face.', '',
   '["locked", "heavy", "rusted"]',
   '{"locked": true, "lockDc": 15, "breakDc": 18, "openMethod": "prayer"}',
   '[
     {"verb": "inspect", "precondition": "", "outcome": "Reveals the saint symbol and lack of keyhole"},
     {"verb": "pick lock", "precondition": "has thieves tools", "outcome": "DC 15 Dexterity check — the lock mechanism is hidden behind the symbol"},
     {"verb": "force open", "precondition": "", "outcome": "DC 18 Strength check — the door is heavy and rusted shut"},
     {"verb": "pray", "precondition": "knows the Prayer of Saint Maren", "outcome": "The door opens silently"}
   ]'),

  -- Journal in the Bone Hall
  ('obj_journal', 'scene_bone_hall_001', 'Leather Journal', 'A small leather-bound journal, its pages damp but legible. It lies on the floor near the western alcoves.', '',
   '["readable", "clue", "portable"]',
   '{"read": false}',
   '[
     {"verb": "read", "precondition": "", "outcome": "Reveals Brother Halven''s last entries about hearing singing from the tomb"},
     {"verb": "take", "precondition": "", "outcome": "Added to inventory"}
   ]'),

  -- Crossbow Trap on the Stairs
  ('obj_trap_crossbow', 'scene_crypt_stairs_001', 'Tripwire Trap', 'A thin wire stretched across the third-to-last step, nearly invisible in the darkness. Connected to a crossbow mechanism in the wall.', '',
   '["trap", "hidden", "mechanical"]',
   '{"armed": true, "detected": false, "damage": "1d8", "triggerDc": 13}',
   '[
     {"verb": "disarm", "precondition": "detected and has thieves tools", "outcome": "DC 12 Dexterity check to safely disarm"},
     {"verb": "trigger", "precondition": "not detected", "outcome": "1d8 piercing damage, Dexterity save DC 13 for half"},
     {"verb": "avoid", "precondition": "detected", "outcome": "Can step over carefully, no check needed"}
   ]');

-- +goose Down

DELETE FROM scene_objects WHERE scene_id IN (SELECT id FROM scenes WHERE campaign_id = 'camp_chapel_001');
DELETE FROM entities WHERE scene_id IN (SELECT id FROM scenes WHERE campaign_id = 'camp_chapel_001');
DELETE FROM scene_zones WHERE scene_id IN (SELECT id FROM scenes WHERE campaign_id = 'camp_chapel_001');
DELETE FROM scenes WHERE campaign_id = 'camp_chapel_001';
DELETE FROM characters WHERE campaign_id = 'camp_chapel_001';
DELETE FROM campaigns WHERE id = 'camp_chapel_001';
