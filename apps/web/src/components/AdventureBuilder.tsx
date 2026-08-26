import { useState } from "react";
import { api } from "../lib/api";

export interface ModuleData {
  slug?: string;
  campaign?: {
    title?: string;
    genre?: string;
    ruleset?: string;
    strictness?: string;
    tone?: { grit?: number; humor?: number; lethality?: number; heroism?: number };
    tableConfig?: Record<string, unknown>;
  };
  characterTemplates?: Array<Record<string, unknown>>;
  scenes?: Array<Record<string, unknown>>;
}

interface Props {
  onCreated: () => void;
  onCancel: () => void;
  initialModule?: ModuleData;
}

// ── Blank factory helpers ──

function blankScene(index: number): SceneForm {
  return {
    slug: `scene_${index + 1}`,
    title: "",
    summary: "",
    sensory: { sight: [""], sound: [""], smell: [""], atmosphere: [""] },
    exits: [],
    clocks: [],
    hiddenFacts: [],
    visibleFacts: [""],
    zones: [],
    entities: [],
    objects: [],
  };
}

function blankZone(): ZoneForm {
  return { slug: "", name: "", description: "", adjacentZones: [], tags: [] };
}

function blankEntity(): EntityForm {
  return {
    slug: "", name: "", kind: "npc", description: "", disposition: "neutral",
    zone: "", visible: true, knownToPlayer: true, dialogueStyle: "",
    goals: [""], secrets: [], conditions: [],
    hp: null, stats: null, tactics: null,
  };
}

function blankObject(): ObjectForm {
  return {
    slug: "", name: "", description: "", zone: "",
    tags: [], state: {}, interactions: [],
  };
}

function blankCharTemplate(): CharTemplateForm {
  return {
    slug: "", name: "", ancestry: "Human", className: "Fighter", level: 1,
    hp: { current: 10, max: 10 }, armorClass: 10,
    attributes: { strength: 10, dexterity: 10, constitution: 10, intelligence: 10, wisdom: 10, charisma: 10 },
    skills: {}, equipment: [], startingScene: "", startingZone: "",
  };
}

// ── Form state types ──

interface SensoryForm { sight: string[]; sound: string[]; smell: string[]; atmosphere: string[] }
interface ExitForm { direction: string; targetScene: string; description: string; locked: boolean }
interface ClockForm { slug: string; name: string; current: number; max: number; visible: boolean; triggerDescription: string }
interface HiddenFactForm { slug: string; content: string; revealCondition: string; revealed: boolean }
interface ZoneForm { slug: string; name: string; description: string; adjacentZones: string[]; tags: string[] }
interface EntityForm {
  slug: string; name: string; kind: string; description: string; disposition: string;
  zone: string; visible: boolean; knownToPlayer: boolean; dialogueStyle: string;
  goals: string[]; secrets: string[]; conditions: { name: string; source: string; duration: number }[];
  hp: { current: number; max: number } | null;
  stats: { ac: number; attackBonus: number; damageFormula: string } | null;
  tactics: { priority: string[]; morale: number; preferredRange: string; behavior: string } | null;
}
interface ObjForm { slug: string; name: string; description: string; zone: string; tags: string[]; state: Record<string, unknown>; interactions: { verb: string; precondition: string; outcome: string }[] }
interface CharTemplateForm {
  slug: string; name: string; ancestry: string; className: string; level: number;
  hp: { current: number; max: number }; armorClass: number;
  attributes: { strength: number; dexterity: number; constitution: number; intelligence: number; wisdom: number; charisma: number };
  skills: Record<string, number>; equipment: { name: string; tags: string[]; equipped: boolean }[];
  startingScene: string; startingZone: string;
}
interface SceneForm {
  slug: string; title: string; summary: string; sensory: SensoryForm;
  exits: ExitForm[]; clocks: ClockForm[]; hiddenFacts: HiddenFactForm[];
  visibleFacts: string[]; zones: ZoneForm[]; entities: EntityForm[]; objects: ObjForm[];
}
interface SeedForm {
  slug: string; kind: string; trigger: string; connectsTo: string; tone: string; constraints: string[];
}
interface ClueForm {
  slug: string; scene: string; description: string; revealsFactId: string; importance: string;
  discoveryMode: string; primaryMethod: string; backupMethods: string[]; failureOutcome: string;
}

const GENRES = ["fantasy", "sci_fi", "superhero", "horror", "custom"];
const RULESETS = ["mvp_fantasy", "dnd5e_srd", "custom"];
const STRICTNESS = ["cinematic", "balanced", "strict"];
const KINDS = ["npc", "enemy", "ally", "creature"];
const DISPOSITIONS = ["friendly", "neutral", "hostile", "afraid", "suspicious", "unknown"];
const SEED_KINDS = ["npc_backstory", "nearby_location", "faction_response", "rumor", "side_quest"];
const CLUE_IMPORTANCE = ["critical", "useful", "optional"];
const DISCOVERY_MODES = ["automatic", "on_inspection", "on_check", "fail_forward", "optional"];

function moduleToScenes(mod: ModuleData): SceneForm[] {
  if (!mod.scenes?.length) return [blankScene(0)];
  return mod.scenes.map((s: Record<string, unknown>, i: number) => {
    const sensory = (s.sensory ?? {}) as Record<string, unknown>;
    const toStrArr = (v: unknown) => Array.isArray(v) ? v.map(String) : [""];
    return {
      slug: String(s.slug ?? `scene_${i + 1}`),
      title: String(s.title ?? ""),
      summary: String(s.summary ?? ""),
      sensory: {
        sight: toStrArr(sensory.sight),
        sound: toStrArr(sensory.sound),
        smell: toStrArr(sensory.smell),
        atmosphere: toStrArr(sensory.atmosphere),
      },
      exits: Array.isArray(s.exits) ? s.exits.map((e: Record<string, unknown>) => ({
        direction: String(e.direction ?? ""),
        targetScene: String(e.targetScene ?? ""),
        description: String(e.description ?? ""),
        locked: Boolean(e.locked),
      })) : [],
      clocks: Array.isArray(s.clocks) ? s.clocks.map((c: Record<string, unknown>) => ({
        slug: String(c.slug ?? ""),
        name: String(c.name ?? ""),
        current: Number(c.current ?? 0),
        max: Number(c.max ?? 6),
        visible: Boolean(c.visible),
        triggerDescription: String(c.triggerDescription ?? ""),
      })) : [],
      hiddenFacts: Array.isArray(s.hiddenFacts) ? s.hiddenFacts.map((h: Record<string, unknown>) => ({
        slug: String(h.slug ?? ""),
        content: String(h.content ?? ""),
        revealCondition: String(h.revealCondition ?? ""),
        revealed: Boolean(h.revealed),
      })) : [],
      visibleFacts: Array.isArray(s.visibleFacts) ? s.visibleFacts.map(String) : [""],
      zones: Array.isArray(s.zones) ? s.zones.map((z: Record<string, unknown>) => ({
        slug: String(z.slug ?? ""),
        name: String(z.name ?? ""),
        description: String(z.description ?? ""),
        adjacentZones: Array.isArray(z.adjacentZones) ? z.adjacentZones.map(String) : [],
        tags: Array.isArray(z.tags) ? z.tags.map(String) : [],
      })) : [],
      entities: Array.isArray(s.entities) ? s.entities.map((e: Record<string, unknown>) => ({
        slug: String(e.slug ?? ""),
        name: String(e.name ?? ""),
        kind: String(e.kind ?? "npc"),
        description: String(e.description ?? ""),
        disposition: String(e.disposition ?? "neutral"),
        zone: String(e.zone ?? ""),
        visible: e.visible !== false,
        knownToPlayer: e.knownToPlayer !== false,
        dialogueStyle: String(e.dialogueStyle ?? ""),
        goals: Array.isArray(e.goals) ? e.goals.map(String) : [""],
        secrets: Array.isArray(e.secrets) ? e.secrets.map(String) : [],
        conditions: Array.isArray(e.conditions) ? e.conditions.map((c: Record<string, unknown>) => ({
          name: String(c.name ?? ""), source: String(c.source ?? ""), duration: Number(c.duration ?? 0),
        })) : [],
        hp: e.hp ? { current: Number((e.hp as Record<string, unknown>).current ?? 10), max: Number((e.hp as Record<string, unknown>).max ?? 10) } : null,
        stats: e.stats ? { ac: Number((e.stats as Record<string, unknown>).ac ?? 12), attackBonus: Number((e.stats as Record<string, unknown>).attackBonus ?? 3), damageFormula: String((e.stats as Record<string, unknown>).damageFormula ?? "1d6+1") } : null,
        tactics: e.tactics ? { priority: Array.isArray((e.tactics as Record<string, unknown>).priority) ? ((e.tactics as Record<string, unknown>).priority as string[]) : [], morale: Number((e.tactics as Record<string, unknown>).morale ?? 5), preferredRange: String((e.tactics as Record<string, unknown>).preferredRange ?? "melee"), behavior: String((e.tactics as Record<string, unknown>).behavior ?? "tactical") } : null,
      })) : [],
      objects: Array.isArray(s.objects) ? s.objects.map((o: Record<string, unknown>) => ({
        slug: String(o.slug ?? ""),
        name: String(o.name ?? ""),
        description: String(o.description ?? ""),
        zone: String(o.zone ?? ""),
        tags: Array.isArray(o.tags) ? o.tags.map(String) : [],
        state: (o.state ?? {}) as Record<string, unknown>,
        interactions: Array.isArray(o.interactions) ? o.interactions.map((i: Record<string, unknown>) => ({
          verb: String(i.verb ?? ""), precondition: String(i.precondition ?? ""), outcome: String(i.outcome ?? ""),
        })) : [],
      })) : [],
    };
  });
}

function moduleToChars(mod: ModuleData): CharTemplateForm[] {
  if (!mod.characterTemplates?.length) return [blankCharTemplate()];
  return mod.characterTemplates.map((c: Record<string, unknown>) => {
    const attrs = (c.attributes ?? {}) as Record<string, unknown>;
    const hp = (c.hp ?? { current: 10, max: 10 }) as Record<string, unknown>;
    return {
      slug: String(c.slug ?? ""),
      name: String(c.name ?? ""),
      ancestry: String(c.ancestry ?? "Human"),
      className: String(c.className ?? "Fighter"),
      level: Number(c.level ?? 1),
      hp: { current: Number(hp.current ?? 10), max: Number(hp.max ?? 10) },
      armorClass: Number(c.armorClass ?? 10),
      attributes: {
        strength: Number(attrs.strength ?? 10),
        dexterity: Number(attrs.dexterity ?? 10),
        constitution: Number(attrs.constitution ?? 10),
        intelligence: Number(attrs.intelligence ?? 10),
        wisdom: Number(attrs.wisdom ?? 10),
        charisma: Number(attrs.charisma ?? 10),
      },
      skills: (c.skills ?? {}) as Record<string, number>,
      equipment: Array.isArray(c.equipment) ? c.equipment.map((e: Record<string, unknown>) => ({
        name: String(e.name ?? ""), tags: Array.isArray(e.tags) ? e.tags.map(String) : [], equipped: Boolean(e.equipped),
      })) : [],
      startingScene: String(c.startingScene ?? ""),
      startingZone: String(c.startingZone ?? ""),
    };
  });
}

export function AdventureBuilder({ onCreated, onCancel, initialModule }: Props) {
  const init = initialModule;
  // Campaign
  const [title, setTitle] = useState(init?.campaign?.title ?? "");
  const [genre, setGenre] = useState(init?.campaign?.genre ?? "fantasy");
  const [ruleset, setRuleset] = useState(init?.campaign?.ruleset ?? "mvp_fantasy");
  const [strictness, setStrictness] = useState(init?.campaign?.strictness ?? "balanced");
  const [tone, setTone] = useState({
    grit: init?.campaign?.tone?.grit ?? 5,
    humor: init?.campaign?.tone?.humor ?? 5,
    lethality: init?.campaign?.tone?.lethality ?? 5,
    heroism: init?.campaign?.tone?.heroism ?? 5,
  });
  // Scenes
  const [scenes, setScenes] = useState<SceneForm[]>(() => init ? moduleToScenes(init) : [blankScene(0)]);
  // Character templates
  const [chars, setChars] = useState<CharTemplateForm[]>(() => init ? moduleToChars(init) : [blankCharTemplate()]);
  // Expansion seeds & clues
  const [seeds, setSeeds] = useState<SeedForm[]>([]);
  const [clues, setClues] = useState<ClueForm[]>([]);
  // UI
  const [expandedScene, setExpandedScene] = useState<number>(0);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function updateScene(idx: number, patch: Partial<SceneForm>) {
    setScenes((prev) => prev.map((s, i) => i === idx ? { ...s, ...patch } : s));
  }

  function updateChar(idx: number, patch: Partial<CharTemplateForm>) {
    setChars((prev) => prev.map((c, i) => i === idx ? { ...c, ...patch } : c));
  }

  async function handleCreate() {
    if (!title.trim()) { setError("Adventure title is required"); return; }
    const validScenes = scenes.filter((s) => s.title.trim());
    if (validScenes.length === 0) { setError("At least one scene with a title is required"); return; }
    const validChars = chars.filter((c) => c.name.trim());
    if (validChars.length === 0) { setError("At least one character with a name is required"); return; }
    const missingStartScene = validChars.find((c) => !c.startingScene.trim());
    if (missingStartScene) { setError(`Character "${missingStartScene.name}" needs a starting scene slug`); return; }
    const sceneSlugSet = new Set(validScenes.map((s) => s.slug || s.title.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_")));
    const badChar = validChars.find((c) => !sceneSlugSet.has(c.startingScene.trim()));
    if (badChar) { setError(`Character "${badChar.name}" references unknown scene "${badChar.startingScene}". Valid: ${[...sceneSlugSet].join(", ")}`); return; }
    setSaving(true);
    setError(null);
    try {
      const module = {
        $schema: "referee-loop-module-v1",
        slug: title.trim().toLowerCase().replace(/[^a-z0-9]+/g, "-"),
        campaign: {
          title: title.trim(), genre, ruleset, strictness, tone,
          tableConfig: { violence: "standard", puzzleDiff: "medium", failureStyle: "consequential", npcVerbosity: "natural" },
        },
        characterTemplates: validChars.map((c) => ({
          ...c,
          slug: c.slug || c.name.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_"),
          skills: Object.fromEntries(Object.entries(c.skills).filter(([, v]) => v !== 0)),
        })),
        expansionSeeds: seeds.filter((s) => s.trigger.trim()).map((s) => ({
          slug: s.slug || s.trigger.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_").slice(0, 30),
          kind: s.kind, trigger: s.trigger, tone: s.tone,
          connectsTo: s.connectsTo ? JSON.parse(s.connectsTo || "{}") : {},
          constraints: s.constraints.filter(Boolean),
        })),
        clues: clues.filter((c) => c.description.trim()).map((c) => ({
          slug: c.slug || c.description.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_").slice(0, 30),
          scene: c.scene, description: c.description, revealsFactId: c.revealsFactId,
          importance: c.importance, discoveryMode: c.discoveryMode,
          primaryMethod: c.primaryMethod, backupMethods: c.backupMethods.filter(Boolean),
          failureOutcome: c.failureOutcome,
        })),
        scenes: validScenes.map((s) => ({
          ...s,
          slug: s.slug || s.title.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_"),
          sensory: {
            sight: s.sensory.sight.filter(Boolean),
            sound: s.sensory.sound.filter(Boolean),
            smell: s.sensory.smell.filter(Boolean),
            atmosphere: s.sensory.atmosphere.filter(Boolean),
          },
          visibleFacts: s.visibleFacts.filter(Boolean),
          entities: s.entities.filter((e) => e.name.trim()).map((e) => ({
            ...e,
            slug: e.slug || e.name.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_"),
            goals: e.goals.filter(Boolean),
            secrets: e.secrets.filter(Boolean),
          })),
          objects: s.objects.filter((o) => o.name.trim()).map((o) => ({
            ...o,
            slug: o.slug || o.name.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_"),
          })),
          zones: s.zones.filter((z) => z.name.trim()).map((z) => ({
            ...z,
            slug: z.slug || z.name.trim().toLowerCase().replace(/[^a-z0-9]+/g, "_"),
          })),
          exits: s.exits.filter((e) => e.direction.trim()),
          clocks: s.clocks.filter((c) => c.name.trim()),
          hiddenFacts: s.hiddenFacts.filter((h) => h.content.trim()),
        })),
      };
      await api.importModule(module);
      onCreated();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to create adventure");
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="h-screen flex flex-col overflow-hidden">
      {/* Header */}
      <div className="shrink-0 px-6 py-4 border-b border-[var(--color-border)] bg-[var(--color-bg-panel)] flex items-center justify-between">
        <h1 className="text-xl font-bold text-[var(--color-text-primary)]">Create Adventure</h1>
        <div className="flex gap-2">
          <button onClick={onCancel} className="text-xs px-3 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]">
            Cancel
          </button>
          <button onClick={handleCreate} disabled={saving} className="text-xs px-4 py-1 rounded bg-[var(--color-accent)] text-[var(--color-bg-main)] font-medium hover:opacity-90 disabled:opacity-50">
            {saving ? "Creating..." : "Create Adventure"}
          </button>
        </div>
      </div>

      {error && <p className="px-6 py-2 text-sm text-[var(--color-accent)] bg-[var(--color-bg-panel)]">{error}</p>}

      <div className="flex-1 overflow-y-auto p-6">
        <div className="max-w-3xl mx-auto flex flex-col gap-8">

          {/* ── Campaign Info ── */}
          <Section title="Campaign">
            <Field label="Title">
              <TextInput value={title} onChange={setTitle} placeholder="My Adventure" />
            </Field>
            <div className="grid grid-cols-3 gap-4">
              <Field label="Genre">
                <Select value={genre} onChange={setGenre} options={GENRES} />
              </Field>
              <Field label="Ruleset">
                <Select value={ruleset} onChange={setRuleset} options={RULESETS} />
              </Field>
              <Field label="Strictness">
                <Select value={strictness} onChange={setStrictness} options={STRICTNESS} />
              </Field>
            </div>
            <div className="grid grid-cols-4 gap-4">
              {(["grit", "humor", "lethality", "heroism"] as const).map((k) => (
                <Field key={k} label={k.charAt(0).toUpperCase() + k.slice(1)}>
                  <NumInput value={tone[k]} onChange={(v) => setTone({ ...tone, [k]: v })} min={1} max={10} />
                </Field>
              ))}
            </div>
          </Section>

          {/* ── Scenes ── */}
          <Section title="Scenes">
            {scenes.map((scene, si) => (
              <div key={si} className="border border-[var(--color-border)] rounded-lg overflow-hidden">
                <button
                  onClick={() => setExpandedScene(expandedScene === si ? -1 : si)}
                  className="w-full px-4 py-3 flex items-center justify-between bg-[var(--color-bg-panel)] hover:bg-[var(--color-bg-surface)] transition-colors"
                >
                  <span className="font-medium text-[var(--color-text-primary)]">
                    {scene.title || `Scene ${si + 1}`}
                    <span className="text-xs text-[var(--color-text-muted)] ml-2">({scene.slug})</span>
                  </span>
                  <div className="flex gap-2 items-center">
                    {scenes.length > 1 && (
                      <span onClick={(e) => { e.stopPropagation(); setScenes((p) => p.filter((_, i) => i !== si)); }} className="text-xs text-[var(--color-text-muted)] hover:text-[var(--color-accent)] cursor-pointer">
                        Remove
                      </span>
                    )}
                    <span className="text-xs text-[var(--color-text-muted)]">{expandedScene === si ? "▲" : "▼"}</span>
                  </div>
                </button>

                {expandedScene === si && (
                  <div className="p-4 flex flex-col gap-4">
                    <div className="grid grid-cols-2 gap-4">
                      <Field label="Slug">
                        <TextInput value={scene.slug} onChange={(v) => updateScene(si, { slug: v })} placeholder="scene_slug" />
                      </Field>
                      <Field label="Title">
                        <TextInput value={scene.title} onChange={(v) => updateScene(si, { title: v })} placeholder="Scene Title" />
                      </Field>
                    </div>
                    <Field label="Summary">
                      <textarea
                        value={scene.summary}
                        onChange={(e) => updateScene(si, { summary: e.target.value })}
                        rows={3}
                        className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
                        placeholder="Describe this location..."
                      />
                    </Field>

                    {/* Sensory */}
                    <SubSection title="Sensory Details">
                      {(["sight", "sound", "smell", "atmosphere"] as const).map((sense) => (
                        <Field key={sense} label={sense.charAt(0).toUpperCase() + sense.slice(1)}>
                          <StringList
                            items={scene.sensory[sense]}
                            onChange={(items) => updateScene(si, { sensory: { ...scene.sensory, [sense]: items } })}
                            placeholder={`Add ${sense} detail...`}
                          />
                        </Field>
                      ))}
                    </SubSection>

                    {/* Visible Facts */}
                    <SubSection title="Visible Facts">
                      <StringList
                        items={scene.visibleFacts}
                        onChange={(items) => updateScene(si, { visibleFacts: items })}
                        placeholder="Add a visible fact..."
                      />
                    </SubSection>

                    {/* Exits */}
                    <SubSection title="Exits">
                      {scene.exits.map((ex, ei) => (
                        <div key={ei} className="flex gap-2 items-start">
                          <TextInput value={ex.direction} onChange={(v) => {
                            const exits = [...scene.exits]; exits[ei] = { ...ex, direction: v }; updateScene(si, { exits });
                          }} placeholder="Direction" />
                          <TextInput value={ex.targetScene} onChange={(v) => {
                            const exits = [...scene.exits]; exits[ei] = { ...ex, targetScene: v }; updateScene(si, { exits });
                          }} placeholder="Target scene slug" />
                          <TextInput value={ex.description} onChange={(v) => {
                            const exits = [...scene.exits]; exits[ei] = { ...ex, description: v }; updateScene(si, { exits });
                          }} placeholder="Description" />
                          <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)] shrink-0">
                            <input type="checkbox" checked={ex.locked} onChange={(e) => {
                              const exits = [...scene.exits]; exits[ei] = { ...ex, locked: e.target.checked }; updateScene(si, { exits });
                            }} /> Locked
                          </label>
                          <RemoveBtn onClick={() => updateScene(si, { exits: scene.exits.filter((_, i) => i !== ei) })} />
                        </div>
                      ))}
                      <AddBtn label="Add Exit" onClick={() => updateScene(si, { exits: [...scene.exits, { direction: "", targetScene: "", description: "", locked: false }] })} />
                    </SubSection>

                    {/* Zones */}
                    <SubSection title="Tactical Zones">
                      {scene.zones.map((z, zi) => (
                        <div key={zi} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-2">
                          <div className="flex gap-2">
                            <TextInput value={z.slug} onChange={(v) => {
                              const zones = [...scene.zones]; zones[zi] = { ...z, slug: v }; updateScene(si, { zones });
                            }} placeholder="slug" />
                            <TextInput value={z.name} onChange={(v) => {
                              const zones = [...scene.zones]; zones[zi] = { ...z, name: v }; updateScene(si, { zones });
                            }} placeholder="Zone Name" />
                            <RemoveBtn onClick={() => updateScene(si, { zones: scene.zones.filter((_, i) => i !== zi) })} />
                          </div>
                          <TextInput value={z.description} onChange={(v) => {
                            const zones = [...scene.zones]; zones[zi] = { ...z, description: v }; updateScene(si, { zones });
                          }} placeholder="Description" />
                          <TextInput value={z.adjacentZones.join(", ")} onChange={(v) => {
                            const zones = [...scene.zones]; zones[zi] = { ...z, adjacentZones: v.split(",").map((s) => s.trim()).filter(Boolean) }; updateScene(si, { zones });
                          }} placeholder="Adjacent zone slugs (comma-separated)" />
                        </div>
                      ))}
                      <AddBtn label="Add Zone" onClick={() => updateScene(si, { zones: [...scene.zones, blankZone()] })} />
                    </SubSection>

                    {/* Entities */}
                    <SubSection title="Entities (NPCs / Enemies)">
                      {scene.entities.map((ent, ei) => (
                        <div key={ei} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-2">
                          <div className="flex gap-2">
                            <TextInput value={ent.slug} onChange={(v) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, slug: v }; updateScene(si, { entities });
                            }} placeholder="slug" />
                            <TextInput value={ent.name} onChange={(v) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, name: v }; updateScene(si, { entities });
                            }} placeholder="Name" />
                            <Select value={ent.kind} onChange={(v) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, kind: v }; updateScene(si, { entities });
                            }} options={KINDS} />
                            <Select value={ent.disposition} onChange={(v) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, disposition: v }; updateScene(si, { entities });
                            }} options={DISPOSITIONS} />
                            <RemoveBtn onClick={() => updateScene(si, { entities: scene.entities.filter((_, i) => i !== ei) })} />
                          </div>
                          <textarea
                            value={ent.description}
                            onChange={(e) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, description: e.target.value }; updateScene(si, { entities });
                            }}
                            rows={2}
                            className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
                            placeholder="Description..."
                          />
                          <TextInput value={ent.dialogueStyle} onChange={(v) => {
                            const entities = [...scene.entities]; entities[ei] = { ...ent, dialogueStyle: v }; updateScene(si, { entities });
                          }} placeholder="Dialogue style" />
                          <Field label="Goals">
                            <StringList items={ent.goals} onChange={(items) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, goals: items }; updateScene(si, { entities });
                            }} placeholder="Add goal..." />
                          </Field>
                          <Field label="Secrets">
                            <StringList items={ent.secrets.length ? ent.secrets : [""]} onChange={(items) => {
                              const entities = [...scene.entities]; entities[ei] = { ...ent, secrets: items }; updateScene(si, { entities });
                            }} placeholder="Add secret..." />
                          </Field>
                          <div className="flex gap-4 items-center">
                            <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)]">
                              <input type="checkbox" checked={ent.visible} onChange={(e) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, visible: e.target.checked }; updateScene(si, { entities });
                              }} /> Visible
                            </label>
                            <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)]">
                              <input type="checkbox" checked={ent.knownToPlayer} onChange={(e) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, knownToPlayer: e.target.checked }; updateScene(si, { entities });
                              }} /> Known to Player
                            </label>
                            <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)]">
                              <input type="checkbox" checked={ent.hp !== null} onChange={(e) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, hp: e.target.checked ? { current: 10, max: 10 } : null }; updateScene(si, { entities });
                              }} /> Has HP
                            </label>
                            <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)]">
                              <input type="checkbox" checked={ent.stats !== null} onChange={(e) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, stats: e.target.checked ? { ac: 12, attackBonus: 3, damageFormula: "1d6+1" } : null }; updateScene(si, { entities });
                              }} /> Has Combat Stats
                            </label>
                          </div>
                          {ent.hp && (
                            <div className="flex gap-4">
                              <Field label="HP Current"><NumInput value={ent.hp.current} onChange={(v) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, hp: { ...ent.hp!, current: v } }; updateScene(si, { entities });
                              }} min={0} max={999} /></Field>
                              <Field label="HP Max"><NumInput value={ent.hp.max} onChange={(v) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, hp: { ...ent.hp!, max: v } }; updateScene(si, { entities });
                              }} min={1} max={999} /></Field>
                            </div>
                          )}
                          {ent.stats && (
                            <div className="flex gap-4">
                              <Field label="AC"><NumInput value={ent.stats.ac} onChange={(v) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, stats: { ...ent.stats!, ac: v } }; updateScene(si, { entities });
                              }} min={1} max={30} /></Field>
                              <Field label="Attack Bonus"><NumInput value={ent.stats.attackBonus} onChange={(v) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, stats: { ...ent.stats!, attackBonus: v } }; updateScene(si, { entities });
                              }} min={-5} max={20} /></Field>
                              <Field label="Damage"><TextInput value={ent.stats.damageFormula} onChange={(v) => {
                                const entities = [...scene.entities]; entities[ei] = { ...ent, stats: { ...ent.stats!, damageFormula: v } }; updateScene(si, { entities });
                              }} placeholder="1d6+2" /></Field>
                            </div>
                          )}
                        </div>
                      ))}
                      <AddBtn label="Add Entity" onClick={() => updateScene(si, { entities: [...scene.entities, blankEntity()] })} />
                    </SubSection>

                    {/* Objects */}
                    <SubSection title="Objects">
                      {scene.objects.map((obj, oi) => (
                        <div key={oi} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-2">
                          <div className="flex gap-2">
                            <TextInput value={obj.slug} onChange={(v) => {
                              const objects = [...scene.objects]; objects[oi] = { ...obj, slug: v }; updateScene(si, { objects });
                            }} placeholder="slug" />
                            <TextInput value={obj.name} onChange={(v) => {
                              const objects = [...scene.objects]; objects[oi] = { ...obj, name: v }; updateScene(si, { objects });
                            }} placeholder="Object Name" />
                            <RemoveBtn onClick={() => updateScene(si, { objects: scene.objects.filter((_, i) => i !== oi) })} />
                          </div>
                          <textarea
                            value={obj.description}
                            onChange={(e) => {
                              const objects = [...scene.objects]; objects[oi] = { ...obj, description: e.target.value }; updateScene(si, { objects });
                            }}
                            rows={2}
                            className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
                            placeholder="Description..."
                          />
                          <TextInput value={obj.tags.join(", ")} onChange={(v) => {
                            const objects = [...scene.objects]; objects[oi] = { ...obj, tags: v.split(",").map((s) => s.trim()).filter(Boolean) }; updateScene(si, { objects });
                          }} placeholder="Tags (comma-separated)" />
                          <Field label="Interactions">
                            {obj.interactions.map((inter, ii) => (
                              <div key={ii} className="flex gap-2 mb-1">
                                <TextInput value={inter.verb} onChange={(v) => {
                                  const objects = [...scene.objects]; const inters = [...obj.interactions]; inters[ii] = { ...inter, verb: v }; objects[oi] = { ...obj, interactions: inters }; updateScene(si, { objects });
                                }} placeholder="Verb" />
                                <TextInput value={inter.precondition} onChange={(v) => {
                                  const objects = [...scene.objects]; const inters = [...obj.interactions]; inters[ii] = { ...inter, precondition: v }; objects[oi] = { ...obj, interactions: inters }; updateScene(si, { objects });
                                }} placeholder="Precondition" />
                                <TextInput value={inter.outcome} onChange={(v) => {
                                  const objects = [...scene.objects]; const inters = [...obj.interactions]; inters[ii] = { ...inter, outcome: v }; objects[oi] = { ...obj, interactions: inters }; updateScene(si, { objects });
                                }} placeholder="Outcome" />
                                <RemoveBtn onClick={() => {
                                  const objects = [...scene.objects]; objects[oi] = { ...obj, interactions: obj.interactions.filter((_, i) => i !== ii) }; updateScene(si, { objects });
                                }} />
                              </div>
                            ))}
                            <AddBtn label="Add Interaction" onClick={() => {
                              const objects = [...scene.objects]; objects[oi] = { ...obj, interactions: [...obj.interactions, { verb: "", precondition: "", outcome: "" }] }; updateScene(si, { objects });
                            }} />
                          </Field>
                        </div>
                      ))}
                      <AddBtn label="Add Object" onClick={() => updateScene(si, { objects: [...scene.objects, blankObject()] })} />
                    </SubSection>

                    {/* Hidden Facts */}
                    <SubSection title="Hidden Facts">
                      {scene.hiddenFacts.map((hf, hi) => (
                        <div key={hi} className="flex gap-2 items-start">
                          <TextInput value={hf.slug} onChange={(v) => {
                            const hfs = [...scene.hiddenFacts]; hfs[hi] = { ...hf, slug: v }; updateScene(si, { hiddenFacts: hfs });
                          }} placeholder="slug" />
                          <TextInput value={hf.content} onChange={(v) => {
                            const hfs = [...scene.hiddenFacts]; hfs[hi] = { ...hf, content: v }; updateScene(si, { hiddenFacts: hfs });
                          }} placeholder="Hidden fact content" />
                          <TextInput value={hf.revealCondition} onChange={(v) => {
                            const hfs = [...scene.hiddenFacts]; hfs[hi] = { ...hf, revealCondition: v }; updateScene(si, { hiddenFacts: hfs });
                          }} placeholder="Reveal condition" />
                          <RemoveBtn onClick={() => updateScene(si, { hiddenFacts: scene.hiddenFacts.filter((_, i) => i !== hi) })} />
                        </div>
                      ))}
                      <AddBtn label="Add Hidden Fact" onClick={() => updateScene(si, { hiddenFacts: [...scene.hiddenFacts, { slug: "", content: "", revealCondition: "", revealed: false }] })} />
                    </SubSection>

                    {/* Clocks */}
                    <SubSection title="Clocks">
                      {scene.clocks.map((cl, ci) => (
                        <div key={ci} className="flex gap-2 items-start">
                          <TextInput value={cl.slug} onChange={(v) => {
                            const clocks = [...scene.clocks]; clocks[ci] = { ...cl, slug: v }; updateScene(si, { clocks });
                          }} placeholder="slug" />
                          <TextInput value={cl.name} onChange={(v) => {
                            const clocks = [...scene.clocks]; clocks[ci] = { ...cl, name: v }; updateScene(si, { clocks });
                          }} placeholder="Clock name" />
                          <NumInput value={cl.current} onChange={(v) => {
                            const clocks = [...scene.clocks]; clocks[ci] = { ...cl, current: v }; updateScene(si, { clocks });
                          }} min={0} max={99} />
                          <span className="text-[var(--color-text-muted)] self-center">/</span>
                          <NumInput value={cl.max} onChange={(v) => {
                            const clocks = [...scene.clocks]; clocks[ci] = { ...cl, max: v }; updateScene(si, { clocks });
                          }} min={1} max={99} />
                          <label className="flex items-center gap-1 text-xs text-[var(--color-text-muted)] shrink-0">
                            <input type="checkbox" checked={cl.visible} onChange={(e) => {
                              const clocks = [...scene.clocks]; clocks[ci] = { ...cl, visible: e.target.checked }; updateScene(si, { clocks });
                            }} /> Visible
                          </label>
                          <RemoveBtn onClick={() => updateScene(si, { clocks: scene.clocks.filter((_, i) => i !== ci) })} />
                        </div>
                      ))}
                      <AddBtn label="Add Clock" onClick={() => updateScene(si, { clocks: [...scene.clocks, { slug: "", name: "", current: 0, max: 6, visible: false, triggerDescription: "" }] })} />
                    </SubSection>
                  </div>
                )}
              </div>
            ))}
            <AddBtn label="Add Scene" onClick={() => setScenes([...scenes, blankScene(scenes.length)])} />
          </Section>

          {/* ── Expansion Seeds ── */}
          <Section title="Expansion Seeds">
            <p className="text-xs text-[var(--color-text-muted)] -mt-2">Elastic seams where the world can grow when players explore off-script.</p>
            {seeds.map((seed, si) => (
              <div key={si} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-2">
                <div className="flex gap-2">
                  <TextInput value={seed.slug} onChange={(v) => { const s = [...seeds]; s[si] = { ...seed, slug: v }; setSeeds(s); }} placeholder="slug" />
                  <Select value={seed.kind} onChange={(v) => { const s = [...seeds]; s[si] = { ...seed, kind: v }; setSeeds(s); }} options={SEED_KINDS} />
                  <RemoveBtn onClick={() => setSeeds(seeds.filter((_, i) => i !== si))} />
                </div>
                <Field label="Trigger">
                  <TextInput value={seed.trigger} onChange={(v) => { const s = [...seeds]; s[si] = { ...seed, trigger: v }; setSeeds(s); }} placeholder="When player does/asks about..." />
                </Field>
                <div className="grid grid-cols-2 gap-2">
                  <Field label="Tone">
                    <TextInput value={seed.tone} onChange={(v) => { const s = [...seeds]; s[si] = { ...seed, tone: v }; setSeeds(s); }} placeholder="e.g. mysterious, lighthearted" />
                  </Field>
                  <Field label="Connects To (JSON)">
                    <TextInput value={seed.connectsTo} onChange={(v) => { const s = [...seeds]; s[si] = { ...seed, connectsTo: v }; setSeeds(s); }} placeholder='{"npc": "halven"}' />
                  </Field>
                </div>
                <Field label="Constraints">
                  <StringList items={seed.constraints.length ? seed.constraints : [""]} onChange={(items) => { const s = [...seeds]; s[si] = { ...seed, constraints: items }; setSeeds(s); }} placeholder="Add constraint..." />
                </Field>
              </div>
            ))}
            <AddBtn label="Add Seed" onClick={() => setSeeds([...seeds, { slug: "", kind: "rumor", trigger: "", connectsTo: "", tone: "", constraints: [] }])} />
          </Section>

          {/* ── Clues ── */}
          <Section title="Clues">
            <p className="text-xs text-[var(--color-text-muted)] -mt-2">Critical clues use fail-forward: failure changes cost, not availability.</p>
            {clues.map((clue, ci) => (
              <div key={ci} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-2">
                <div className="flex gap-2">
                  <TextInput value={clue.slug} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, slug: v }; setClues(c); }} placeholder="slug" />
                  <Select value={clue.importance} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, importance: v }; setClues(c); }} options={CLUE_IMPORTANCE} />
                  <Select value={clue.discoveryMode} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, discoveryMode: v }; setClues(c); }} options={DISCOVERY_MODES} />
                  <RemoveBtn onClick={() => setClues(clues.filter((_, i) => i !== ci))} />
                </div>
                <Field label="Description">
                  <textarea
                    value={clue.description}
                    onChange={(e) => { const c = [...clues]; c[ci] = { ...clue, description: e.target.value }; setClues(c); }}
                    rows={2}
                    className="w-full px-3 py-2 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
                    placeholder="What the clue reveals..."
                  />
                </Field>
                <div className="grid grid-cols-2 gap-2">
                  <Field label="Scene (slug)">
                    <TextInput value={clue.scene} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, scene: v }; setClues(c); }} placeholder="Leave empty for global" />
                  </Field>
                  <Field label="Reveals Fact ID">
                    <TextInput value={clue.revealsFactId} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, revealsFactId: v }; setClues(c); }} placeholder="hidden_fact slug" />
                  </Field>
                </div>
                <div className="grid grid-cols-2 gap-2">
                  <Field label="Primary Method">
                    <TextInput value={clue.primaryMethod} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, primaryMethod: v }; setClues(c); }} placeholder="e.g. Investigation DC 15" />
                  </Field>
                  <Field label="Failure Outcome">
                    <TextInput value={clue.failureOutcome} onChange={(v) => { const c = [...clues]; c[ci] = { ...clue, failureOutcome: v }; setClues(c); }} placeholder="What happens on failed check" />
                  </Field>
                </div>
                <Field label="Backup Methods">
                  <StringList items={clue.backupMethods.length ? clue.backupMethods : [""]} onChange={(items) => { const c = [...clues]; c[ci] = { ...clue, backupMethods: items }; setClues(c); }} placeholder="Alternative way to discover..." />
                </Field>
              </div>
            ))}
            <AddBtn label="Add Clue" onClick={() => setClues([...clues, { slug: "", scene: "", description: "", revealsFactId: "", importance: "useful", discoveryMode: "on_inspection", primaryMethod: "", backupMethods: [], failureOutcome: "" }])} />
          </Section>

          {/* ── Character Templates ── */}
          <Section title="Starting Characters">
            {chars.map((ch, ci) => (
              <div key={ci} className="p-3 border border-[var(--color-border)] rounded flex flex-col gap-3">
                <div className="flex gap-2 items-center">
                  <TextInput value={ch.name} onChange={(v) => updateChar(ci, { name: v })} placeholder="Character Name" />
                  <TextInput value={ch.ancestry} onChange={(v) => updateChar(ci, { ancestry: v })} placeholder="Ancestry" />
                  <TextInput value={ch.className} onChange={(v) => updateChar(ci, { className: v })} placeholder="Class" />
                  {chars.length > 1 && <RemoveBtn onClick={() => setChars(chars.filter((_, i) => i !== ci))} />}
                </div>
                <div className="flex gap-4">
                  <Field label="Level"><NumInput value={ch.level} onChange={(v) => updateChar(ci, { level: v })} min={1} max={20} /></Field>
                  <Field label="HP"><NumInput value={ch.hp.max} onChange={(v) => updateChar(ci, { hp: { current: v, max: v } })} min={1} max={999} /></Field>
                  <Field label="AC"><NumInput value={ch.armorClass} onChange={(v) => updateChar(ci, { armorClass: v })} min={1} max={30} /></Field>
                  <Field label="Start Scene">
                    <TextInput value={ch.startingScene} onChange={(v) => updateChar(ci, { startingScene: v })} placeholder="scene slug" />
                  </Field>
                </div>
                <div className="grid grid-cols-6 gap-2">
                  {(["strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"] as const).map((attr) => (
                    <Field key={attr} label={attr.slice(0, 3).toUpperCase()}>
                      <NumInput value={ch.attributes[attr]} onChange={(v) => updateChar(ci, { attributes: { ...ch.attributes, [attr]: v } })} min={1} max={30} />
                    </Field>
                  ))}
                </div>
              </div>
            ))}
            <AddBtn label="Add Character" onClick={() => setChars([...chars, blankCharTemplate()])} />
          </Section>
        </div>
      </div>
    </div>
  );
}

// ── Reusable primitives ──

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div>
      <h2 className="text-sm font-bold uppercase tracking-widest text-[var(--color-accent)] mb-3">{title}</h2>
      <div className="flex flex-col gap-4">{children}</div>
    </div>
  );
}

function SubSection({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="border-t border-[var(--color-border)] pt-3">
      <h3 className="text-xs font-bold text-[var(--color-text-muted)] mb-2">{title}</h3>
      <div className="flex flex-col gap-2">{children}</div>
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

function TextInput({ value, onChange, placeholder }: { value: string; onChange: (v: string) => void; placeholder?: string }) {
  return (
    <input
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      className="flex-1 min-w-0 px-3 py-1.5 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
    />
  );
}

function NumInput({ value, onChange, min, max }: { value: number; onChange: (v: number) => void; min: number; max: number }) {
  return (
    <input
      type="number"
      value={value}
      onChange={(e) => { const v = parseInt(e.target.value, 10); if (!isNaN(v)) onChange(Math.max(min, Math.min(max, v))); }}
      min={min} max={max}
      className="w-16 px-2 py-1.5 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm text-center"
    />
  );
}

function Select({ value, onChange, options }: { value: string; onChange: (v: string) => void; options: string[] }) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="w-full px-3 py-1.5 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
    >
      {options.map((o) => <option key={o} value={o}>{o}</option>)}
    </select>
  );
}

function StringList({ items, onChange, placeholder }: { items: string[]; onChange: (items: string[]) => void; placeholder: string }) {
  return (
    <div className="flex flex-col gap-1">
      {items.map((item, i) => (
        <div key={i} className="flex gap-1">
          <input
            value={item}
            onChange={(e) => { const next = [...items]; next[i] = e.target.value; onChange(next); }}
            placeholder={placeholder}
            className="flex-1 px-3 py-1 rounded border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm"
          />
          {items.length > 1 && (
            <RemoveBtn onClick={() => onChange(items.filter((_, j) => j !== i))} />
          )}
        </div>
      ))}
      <button onClick={() => onChange([...items, ""])} className="text-xs text-[var(--color-text-muted)] hover:text-[var(--color-accent)] self-start">+ Add</button>
    </div>
  );
}

function AddBtn({ label, onClick }: { label: string; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      className="self-start text-sm px-3 py-1.5 rounded border border-dashed border-[var(--color-border)] text-[var(--color-text-muted)] hover:border-[var(--color-accent)] hover:text-[var(--color-text-primary)] transition-colors"
    >
      + {label}
    </button>
  );
}

function RemoveBtn({ onClick }: { onClick: () => void }) {
  return (
    <button onClick={onClick} className="shrink-0 text-xs text-[var(--color-text-muted)] hover:text-[var(--color-accent)] px-1">✕</button>
  );
}
