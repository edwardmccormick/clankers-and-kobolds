import { useState } from "react";
import { api } from "../lib/api";
import type { DevSceneInfo } from "../lib/api";

const ANCESTRIES = ["Human", "Elf", "Dwarf", "Halfling", "Half-Orc", "Gnome", "Tiefling", "Dragonborn"];
const CLASSES = ["Fighter", "Rogue", "Wizard", "Cleric", "Ranger", "Bard", "Paladin", "Barbarian", "Warlock", "Sorcerer", "Monk", "Druid"];
const SKILL_LIST = [
  "athletics", "acrobatics", "stealth", "sleight_of_hand",
  "perception", "investigation", "insight", "survival",
  "persuasion", "deception", "intimidation", "performance",
  "arcana", "history", "nature", "religion", "medicine",
];
const STARTER_EQUIPMENT: Record<string, { name: string; tags: string[] }[]> = {
  Fighter: [
    { name: "Longsword", tags: ["weapon", "melee"] },
    { name: "Shield", tags: ["armor", "shield"] },
    { name: "Chain mail", tags: ["armor", "heavy"] },
  ],
  Rogue: [
    { name: "Short sword", tags: ["weapon", "melee", "finesse"] },
    { name: "Dagger", tags: ["weapon", "melee", "thrown", "finesse"] },
    { name: "Leather armor", tags: ["armor", "light"] },
    { name: "Thieves' tools", tags: ["tool", "lockpicking"] },
  ],
  Wizard: [
    { name: "Quarterstaff", tags: ["weapon", "melee"] },
    { name: "Spellbook", tags: ["arcane_focus"] },
    { name: "Robes", tags: ["armor", "cloth"] },
  ],
  Cleric: [
    { name: "Mace", tags: ["weapon", "melee"] },
    { name: "Shield", tags: ["armor", "shield"] },
    { name: "Scale mail", tags: ["armor", "medium"] },
    { name: "Holy symbol", tags: ["divine_focus"] },
  ],
  Ranger: [
    { name: "Longbow", tags: ["weapon", "ranged"] },
    { name: "Short sword", tags: ["weapon", "melee", "finesse"] },
    { name: "Leather armor", tags: ["armor", "light"] },
  ],
  Bard: [
    { name: "Rapier", tags: ["weapon", "melee", "finesse"] },
    { name: "Lute", tags: ["instrument", "arcane_focus"] },
    { name: "Leather armor", tags: ["armor", "light"] },
  ],
  Paladin: [
    { name: "Longsword", tags: ["weapon", "melee"] },
    { name: "Shield", tags: ["armor", "shield"] },
    { name: "Chain mail", tags: ["armor", "heavy"] },
    { name: "Holy symbol", tags: ["divine_focus"] },
  ],
  Barbarian: [
    { name: "Greataxe", tags: ["weapon", "melee", "two_handed"] },
    { name: "Hide armor", tags: ["armor", "medium"] },
  ],
  Warlock: [
    { name: "Dagger", tags: ["weapon", "melee", "thrown", "finesse"] },
    { name: "Arcane focus", tags: ["arcane_focus"] },
    { name: "Leather armor", tags: ["armor", "light"] },
  ],
  Sorcerer: [
    { name: "Dagger", tags: ["weapon", "melee", "thrown", "finesse"] },
    { name: "Arcane focus", tags: ["arcane_focus"] },
    { name: "Robes", tags: ["armor", "cloth"] },
  ],
  Monk: [
    { name: "Quarterstaff", tags: ["weapon", "melee"] },
    { name: "Dart", tags: ["weapon", "ranged", "thrown"] },
  ],
  Druid: [
    { name: "Scimitar", tags: ["weapon", "melee"] },
    { name: "Wooden shield", tags: ["armor", "shield"] },
    { name: "Leather armor", tags: ["armor", "light"] },
    { name: "Druidic focus", tags: ["divine_focus"] },
  ],
};

interface Props {
  campaignId: string;
  scenes: DevSceneInfo[];
  onCreated: (characterId: string) => void;
  onCancel: () => void;
}

export function CharacterBuilder({ campaignId, scenes, onCreated, onCancel }: Props) {
  const [name, setName] = useState("");
  const [ancestry, setAncestry] = useState(ANCESTRIES[0]);
  const [className, setClassName] = useState(CLASSES[0]);
  const [level, setLevel] = useState(1);
  const [hpMax, setHpMax] = useState(10);
  const [armorClass, setArmorClass] = useState(10);
  const [attrs, setAttrs] = useState({ strength: 10, dexterity: 10, constitution: 10, intelligence: 10, wisdom: 10, charisma: 10 });
  const [skills, setSkills] = useState<Record<string, number>>({});
  const [startingScene, setStartingScene] = useState(scenes[0]?.id ?? "");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function setAttr(key: string, val: number) {
    setAttrs((prev) => ({ ...prev, [key]: val }));
  }

  function setSkill(key: string, val: number) {
    setSkills((prev) => {
      const next = { ...prev };
      if (val === 0) {
        delete next[key];
      } else {
        next[key] = val;
      }
      return next;
    });
  }

  async function handleCreate() {
    if (!name.trim()) {
      setError("Name is required");
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const equipment = (STARTER_EQUIPMENT[className] ?? []).map((e) => ({
        ...e,
        equipped: true,
      }));
      const result = await api.createCharacter(campaignId, {
        name: name.trim(),
        ancestry,
        className,
        level,
        hp: { current: hpMax, max: hpMax },
        armorClass,
        attributes: attrs,
        skills,
        equipment,
        conditions: [],
        position: { sceneId: startingScene, zoneId: "" },
      });
      onCreated(result.id);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to create character");
    } finally {
      setSaving(false);
    }
  }

  const attrTotal = Object.values(attrs).reduce((a, b) => a + b, 0);

  return (
    <div className="h-screen flex flex-col items-center overflow-y-auto p-8">
      <div className="w-full max-w-lg flex flex-col gap-6">
        <div className="flex items-center justify-between">
          <h1 className="text-xl font-bold text-[var(--color-text-primary)]">New Character</h1>
          <button
            onClick={onCancel}
            className="text-xs px-3 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
          >
            Cancel
          </button>
        </div>

        {error && <p className="text-sm text-[var(--color-accent)]">{error}</p>}

        {/* Name */}
        <Field label="Name">
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Character name"
            className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)]"
          />
        </Field>

        {/* Ancestry + Class */}
        <div className="grid grid-cols-2 gap-4">
          <Field label="Ancestry">
            <select
              value={ancestry}
              onChange={(e) => setAncestry(e.target.value)}
              className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)]"
            >
              {ANCESTRIES.map((a) => <option key={a} value={a}>{a}</option>)}
            </select>
          </Field>
          <Field label="Class">
            <select
              value={className}
              onChange={(e) => setClassName(e.target.value)}
              className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)]"
            >
              {CLASSES.map((c) => <option key={c} value={c}>{c}</option>)}
            </select>
          </Field>
        </div>

        {/* Level, HP, AC */}
        <div className="grid grid-cols-3 gap-4">
          <Field label="Level">
            <NumInput value={level} onChange={setLevel} min={1} max={20} />
          </Field>
          <Field label="HP (Max)">
            <NumInput value={hpMax} onChange={setHpMax} min={1} max={999} />
          </Field>
          <Field label="Armor Class">
            <NumInput value={armorClass} onChange={setArmorClass} min={1} max={30} />
          </Field>
        </div>

        {/* Attributes */}
        <Field label={`Attributes (total: ${attrTotal})`}>
          <div className="grid grid-cols-3 gap-3">
            {(["strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"] as const).map((attr) => (
              <div key={attr} className="flex items-center gap-2">
                <label className="text-xs text-[var(--color-text-muted)] w-12 capitalize">{attr.slice(0, 3)}</label>
                <NumInput value={attrs[attr]} onChange={(v) => setAttr(attr, v)} min={1} max={30} />
              </div>
            ))}
          </div>
        </Field>

        {/* Skills */}
        <Field label="Skills (set bonus, 0 = untrained)">
          <div className="grid grid-cols-2 gap-2">
            {SKILL_LIST.map((skill) => (
              <div key={skill} className="flex items-center gap-2">
                <label className="text-xs text-[var(--color-text-muted)] w-24 truncate">{skill.replace("_", " ")}</label>
                <NumInput value={skills[skill] ?? 0} onChange={(v) => setSkill(skill, v)} min={0} max={20} />
              </div>
            ))}
          </div>
        </Field>

        {/* Starting Scene */}
        {scenes.length > 0 && (
          <Field label="Starting Scene">
            <select
              value={startingScene}
              onChange={(e) => setStartingScene(e.target.value)}
              className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)]"
            >
              {scenes.map((s) => <option key={s.id} value={s.id}>{s.title}</option>)}
            </select>
          </Field>
        )}

        {/* Equipment preview */}
        <Field label="Starting Equipment">
          <div className="text-sm text-[var(--color-text-muted)]">
            {(STARTER_EQUIPMENT[className] ?? []).map((e) => e.name).join(", ") || "None"}
          </div>
          <p className="text-xs text-[var(--color-text-muted)] mt-1">Auto-assigned based on class</p>
        </Field>

        {/* Create */}
        <button
          onClick={handleCreate}
          disabled={saving}
          className="w-full py-3 rounded bg-[var(--color-accent)] text-[var(--color-bg-main)] font-medium hover:opacity-90 disabled:opacity-50"
        >
          {saving ? "Creating..." : "Create Character"}
        </button>
      </div>
    </div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <label className="block text-xs font-medium text-[var(--color-text-muted)] mb-1">{label}</label>
      {children}
    </div>
  );
}

function NumInput({ value, onChange, min, max }: { value: number; onChange: (v: number) => void; min: number; max: number }) {
  return (
    <input
      type="number"
      value={value}
      onChange={(e) => {
        const v = parseInt(e.target.value, 10);
        if (!isNaN(v)) onChange(Math.max(min, Math.min(max, v)));
      }}
      min={min}
      max={max}
      className="w-16 px-2 py-1 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm text-center"
    />
  );
}
