import { useState, useEffect } from "react";
import type { DevSceneInfo, Entity, PlayerCharacter } from "../lib/api";
import { api } from "../lib/api";

interface Props {
  campaignId: string;
  characterId: string;
  character: PlayerCharacter | null;
  entities: Entity[];
  onStateChanged: () => void;
}

export function DevToolsPanel({
  campaignId,
  characterId,
  character,
  entities,
  onStateChanged,
}: Props) {
  const [scenes, setScenes] = useState<DevSceneInfo[]>([]);
  const [selectedScene, setSelectedScene] = useState("");
  const [selectedZone, setSelectedZone] = useState("");
  const [status, setStatus] = useState("");

  useEffect(() => {
    api.devListScenes(campaignId).then(setScenes).catch(console.error);
  }, [campaignId]);

  useEffect(() => {
    if (character) {
      setSelectedScene(character.position.sceneId);
      setSelectedZone(character.position.zoneId);
    }
  }, [character]);

  const currentSceneData = scenes.find((s) => s.id === selectedScene);

  async function handleMove() {
    if (!selectedScene || !selectedZone) return;
    try {
      await api.devMoveCharacter(characterId, selectedScene, selectedZone);
      setStatus("Moved!");
      onStateChanged();
    } catch (e) {
      setStatus(`Error: ${e instanceof Error ? e.message : "unknown"}`);
    }
  }

  async function handleSetHP(value: number) {
    try {
      await api.devUpdateCharacterHP(characterId, value);
      setStatus(`HP set to ${value}`);
      onStateChanged();
    } catch (e) {
      setStatus(`Error: ${e instanceof Error ? e.message : "unknown"}`);
    }
  }

  async function handleEntityUpdate(
    entityId: string,
    patch: { visible?: boolean; disposition?: string; hpCurrent?: number; zoneId?: string }
  ) {
    try {
      await api.devUpdateEntity(entityId, patch);
      setStatus(`Entity updated`);
      onStateChanged();
    } catch (e) {
      setStatus(`Error: ${e instanceof Error ? e.message : "unknown"}`);
    }
  }

  return (
    <div className="p-4 space-y-4 text-xs overflow-y-auto h-full">
      <h2 className="text-sm font-bold uppercase tracking-widest text-[var(--color-accent)]">
        Dev Tools
      </h2>

      {status && (
        <div className="text-[var(--color-dice)] bg-[var(--color-bg-main)] rounded px-2 py-1">
          {status}
        </div>
      )}

      {/* Character Position */}
      <section className="space-y-2">
        <h3 className="font-semibold text-[var(--color-text-muted)] uppercase tracking-wider">
          Move Character
        </h3>
        <div className="space-y-1">
          <label className="block text-[var(--color-text-muted)]">Scene</label>
          <select
            value={selectedScene}
            onChange={(e) => {
              setSelectedScene(e.target.value);
              const sc = scenes.find((s) => s.id === e.target.value);
              if (sc && sc.zones.length > 0) {
                setSelectedZone(sc.zones[0].id);
              }
            }}
            className="w-full bg-[var(--color-bg-main)] border border-[var(--color-border)] rounded px-2 py-1 text-[var(--color-text-primary)]"
          >
            {scenes.map((s) => (
              <option key={s.id} value={s.id}>
                {s.title} ({s.id})
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-1">
          <label className="block text-[var(--color-text-muted)]">Zone</label>
          <select
            value={selectedZone}
            onChange={(e) => setSelectedZone(e.target.value)}
            className="w-full bg-[var(--color-bg-main)] border border-[var(--color-border)] rounded px-2 py-1 text-[var(--color-text-primary)]"
          >
            {currentSceneData?.zones.map((z) => (
              <option key={z.id} value={z.id}>
                {z.name} ({z.id})
              </option>
            ))}
          </select>
        </div>
        <button
          onClick={handleMove}
          className="px-3 py-1 rounded bg-[var(--color-accent)] text-white hover:opacity-90"
        >
          Teleport
        </button>
      </section>

      {/* Character HP */}
      {character && (
        <section className="space-y-2">
          <h3 className="font-semibold text-[var(--color-text-muted)] uppercase tracking-wider">
            Character HP ({character.hp.current}/{character.hp.max})
          </h3>
          <div className="flex gap-1">
            <button
              onClick={() => handleSetHP(character.hp.max)}
              className="px-2 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
            >
              Full
            </button>
            <button
              onClick={() => handleSetHP(Math.floor(character.hp.max / 2))}
              className="px-2 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
            >
              Half
            </button>
            <button
              onClick={() => handleSetHP(1)}
              className="px-2 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
            >
              1 HP
            </button>
            <button
              onClick={() => handleSetHP(0)}
              className="px-2 py-1 rounded border border-[var(--color-border)] text-[var(--color-accent)] hover:opacity-90"
            >
              0 HP
            </button>
          </div>
        </section>
      )}

      {/* Entities */}
      <section className="space-y-2">
        <h3 className="font-semibold text-[var(--color-text-muted)] uppercase tracking-wider">
          Entities
        </h3>
        {entities.length === 0 && (
          <p className="text-[var(--color-text-muted)] italic">No entities in scene</p>
        )}
        {entities.map((ent) => (
          <div
            key={ent.id}
            className="border border-[var(--color-border)] rounded p-2 space-y-1"
          >
            <div className="flex items-center justify-between">
              <span className="font-medium text-[var(--color-text-primary)]">
                {ent.name}
              </span>
              <span className="text-[var(--color-text-muted)]">
                {ent.disposition} {!ent.visible && "(hidden)"}
              </span>
            </div>
            {ent.hp && (
              <div className="text-[var(--color-text-muted)]">
                HP: {ent.hp.current}/{ent.hp.max}
              </div>
            )}
            <div className="flex flex-wrap gap-1 mt-1">
              <button
                onClick={() =>
                  handleEntityUpdate(ent.id, { visible: !ent.visible })
                }
                className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
              >
                {ent.visible ? "Hide" : "Show"}
              </button>
              {ent.disposition !== "dead" && (
                <>
                  <button
                    onClick={() =>
                      handleEntityUpdate(ent.id, { disposition: "hostile" })
                    }
                    className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-accent)] hover:opacity-90"
                  >
                    Hostile
                  </button>
                  <button
                    onClick={() =>
                      handleEntityUpdate(ent.id, { disposition: "friendly" })
                    }
                    className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
                  >
                    Friendly
                  </button>
                  <button
                    onClick={() =>
                      handleEntityUpdate(ent.id, { disposition: "neutral" })
                    }
                    className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
                  >
                    Neutral
                  </button>
                </>
              )}
              {ent.disposition === "dead" && (
                <button
                  onClick={() =>
                    handleEntityUpdate(ent.id, {
                      disposition: "hostile",
                      visible: true,
                      hpCurrent: ent.hp?.max ?? 10,
                    })
                  }
                  className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
                >
                  Revive
                </button>
              )}
              {ent.hp && (
                <>
                  <button
                    onClick={() =>
                      handleEntityUpdate(ent.id, { hpCurrent: ent.hp!.max })
                    }
                    className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
                  >
                    Full HP
                  </button>
                  <button
                    onClick={() => handleEntityUpdate(ent.id, { hpCurrent: 1 })}
                    className="px-2 py-0.5 rounded border border-[var(--color-border)] text-[var(--color-text-primary)] hover:border-[var(--color-accent)]"
                  >
                    1 HP
                  </button>
                </>
              )}
            </div>
          </div>
        ))}
      </section>
    </div>
  );
}
