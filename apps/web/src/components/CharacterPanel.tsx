import type { PlayerCharacter } from "../lib/api";

interface Props {
  character: PlayerCharacter | null;
}

export function CharacterPanel({ character }: Props) {
  if (!character) {
    return (
      <p className="text-sm text-[var(--color-text-muted)] italic">
        No character loaded
      </p>
    );
  }

  const hpPct = (character.hp.current / character.hp.max) * 100;
  const hpColor =
    hpPct > 50 ? "bg-green-600" : hpPct > 25 ? "bg-yellow-500" : "bg-red-600";

  const equipment = character.equipment ?? [];
  const conditions = character.conditions ?? [];

  const equipped = equipment.filter((e) => e.equipped);
  const carried = equipment.filter((e) => !e.equipped);

  return (
    <div className="flex flex-col gap-4">
      <section>
        <p className="text-[var(--color-text-primary)] font-medium">
          {character.name}
        </p>
        <p className="text-xs text-[var(--color-text-muted)]">
          {character.ancestry} {character.className} · Level {character.level}
        </p>
      </section>

      <section>
        <div className="flex gap-6 text-sm mb-2">
          <div>
            <span className="text-[var(--color-text-muted)]">HP</span>{" "}
            <span className="text-[var(--color-text-primary)] font-medium">
              {character.hp.current}/{character.hp.max}
            </span>
          </div>
          <div>
            <span className="text-[var(--color-text-muted)]">AC</span>{" "}
            <span className="text-[var(--color-text-primary)] font-medium">
              {character.armorClass}
            </span>
          </div>
        </div>
        <div className="w-full h-1.5 bg-[var(--color-bg-input)] rounded-full overflow-hidden">
          <div
            className={`h-full ${hpColor} transition-all`}
            style={{ width: `${hpPct}%` }}
          />
        </div>
      </section>

      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          Equipped
        </h3>
        <ul className="text-sm space-y-0.5">
          {equipped.map((item, i) => (
            <li key={i} className="text-[var(--color-text-primary)]">
              • {item.name}
            </li>
          ))}
        </ul>
      </section>

      {carried.length > 0 && (
        <section>
          <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
            Carried
          </h3>
          <ul className="text-sm space-y-0.5">
            {carried.map((item, i) => (
              <li key={i} className="text-[var(--color-text-muted)]">
                • {item.name}
              </li>
            ))}
          </ul>
        </section>
      )}

      <section>
        <h3 className="text-sm font-semibold uppercase tracking-wider text-[var(--color-text-muted)] mb-2">
          Conditions
        </h3>
        {conditions.length === 0 ? (
          <p className="text-sm text-[var(--color-text-muted)]">None</p>
        ) : (
          <ul className="text-sm space-y-0.5">
            {conditions.map((cond, i) => (
              <li key={i} className="text-[var(--color-accent)]">
                • {cond.name}
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  );
}
