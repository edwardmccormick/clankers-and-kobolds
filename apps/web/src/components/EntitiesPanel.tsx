import type { Entity } from "../lib/api";

interface Props {
  entities: Entity[];
}

export function EntitiesPanel({ entities }: Props) {
  const alive = entities.filter(
    (e) => e.visible && e.knownToPlayer && e.disposition !== "dead" && (!e.hp || e.hp.current > 0)
  );
  const allies = alive.filter(
    (e) => e.kind === "ally" || e.kind === "npc"
  );
  const enemies = alive.filter(
    (e) => e.kind === "enemy" || e.kind === "creature"
  );

  return (
    <div className="flex flex-col gap-4">
      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          Allies / NPCs
        </h3>
        {allies.length === 0 ? (
          <p className="text-sm text-[var(--color-text-muted)] italic">
            None present
          </p>
        ) : (
          <ul className="text-sm space-y-1.5">
            {allies.map((e) => (
              <li key={e.id}>
                <span className="text-[var(--color-npc)] font-medium">
                  {e.name}
                </span>
                <span className="text-xs text-[var(--color-text-muted)] ml-1">
                  — {e.disposition}
                </span>
                {(e.conditions ?? []).length > 0 && (
                  <span className="text-xs text-[var(--color-accent)] ml-1">
                    ({(e.conditions ?? []).map((c) => c.name).join(", ")})
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          Enemies / Threats
        </h3>
        {enemies.length === 0 ? (
          <p className="text-sm text-[var(--color-text-muted)] italic">
            None present
          </p>
        ) : (
          <ul className="text-sm space-y-1.5">
            {enemies.map((e) => (
              <li key={e.id}>
                <span className="text-[var(--color-accent)] font-medium">
                  {e.name}
                </span>
                <span className="text-xs text-[var(--color-text-muted)] ml-1">
                  — {e.disposition}
                </span>
                {e.hp && (
                  <span className="text-xs text-[var(--color-text-muted)] ml-1">
                    · HP {e.hp.current}/{e.hp.max}
                  </span>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
