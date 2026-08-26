import { useEffect, useState } from "react";
import type { DMContract } from "../lib/api";
import { api } from "../lib/api";

interface Props {
  campaignId: string;
  sceneId: string;
}

export function ContractsPanel({ campaignId, sceneId }: Props) {
  const [contracts, setContracts] = useState<DMContract[]>([]);
  const [collapsed, setCollapsed] = useState(true);

  useEffect(() => {
    api.getActiveContracts(campaignId, sceneId).then(setContracts).catch(() => setContracts([]));
  }, [campaignId, sceneId]);

  if (contracts.length === 0) return null;

  return (
    <div>
      <button
        onClick={() => setCollapsed(!collapsed)}
        className="w-full flex items-center justify-between text-left text-xs text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] transition-colors"
      >
        <span>DM Guidance ({contracts.length})</span>
        <span className="text-[10px]">{collapsed ? "+" : "−"}</span>
      </button>

      {!collapsed && (
        <div className="mt-2 space-y-2">
          {contracts.map((c) => (
            <div key={c.id} className="text-xs space-y-1 border-l-2 border-[var(--color-dm)] pl-2">
              <p className="text-[var(--color-text-muted)] italic">
                &ldquo;{c.playerPrompt}&rdquo;
              </p>
              {c.proposedChecks.map((check, i) => (
                <p key={i} className="text-[var(--color-dice)]">
                  {check.difficulty} {check.skill || check.ability}
                  {check.dc ? ` (DC ${check.dc})` : ""}
                </p>
              ))}
              <p className="text-[10px] text-[var(--color-text-muted)]">
                expires: {c.expiresOn.replace("_", " ")}
              </p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
