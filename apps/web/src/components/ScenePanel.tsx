import type { Scene, PlayerCharacter } from "../lib/api";

interface Props {
  scene: Scene | null;
  character: PlayerCharacter | null;
}

export function ScenePanel({ scene, character }: Props) {
  if (!scene) {
    return (
      <p className="text-sm text-[var(--color-text-muted)] italic">
        No scene loaded
      </p>
    );
  }

  const objects = scene.objects ?? [];
  const entities = scene.entities ?? [];
  const exits = scene.exits ?? [];
  const sight = scene.sensoryDescription?.sight ?? [];

  const visibleObjects = objects.filter((obj) => !obj.tags.includes("hidden"));
  const visibleEntities = entities.filter((e) => e.visible && e.knownToPlayer);

  const playerZone = character?.position.zoneId;
  const currentZone = playerZone
    ? (scene.zones ?? []).find((z) => z.id === playerZone)
    : null;

  return (
    <div className="flex flex-col gap-4">
      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-1">
          Location
        </h3>
        <p className="text-[var(--color-text-primary)] font-medium">
          {scene.title}
        </p>
        {currentZone && (
          <p className="text-xs text-[var(--color-dice)] mt-1">
            Position: {currentZone.name}
          </p>
        )}
      </section>

      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          You see
        </h3>
        <ul className="text-sm space-y-1">
          {sight.map((s, i) => (
            <li key={i} className="text-[var(--color-text-primary)]">
              • {s}
            </li>
          ))}
          {visibleObjects.map((obj) => (
            <li key={obj.id} className="text-[var(--color-narrator)]">
              • {obj.name}
            </li>
          ))}
        </ul>
      </section>

      {visibleEntities.length > 0 && (
        <section>
          <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
            Present
          </h3>
          <ul className="text-sm space-y-1">
            {visibleEntities.map((e) => (
              <li key={e.id} className="text-[var(--color-text-primary)]">
                • {e.name}
                <span className="text-xs text-[var(--color-text-muted)] ml-1">
                  — {e.disposition}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}

      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          Exits
        </h3>
        <ul className="text-sm space-y-1">
          {exits.map((exit, i) => (
            <li key={i} className="text-[var(--color-text-primary)]">
              • <span className="font-medium">{exit.direction}:</span>{" "}
              {exit.description}
              {exit.locked && (
                <span className="text-[var(--color-accent)] text-xs ml-1">
                  (locked)
                </span>
              )}
            </li>
          ))}
        </ul>
      </section>
    </div>
  );
}
