import { useState, useEffect } from "react";
import type { GameEvent, Scene, DMContract, CostSummaryResponse, CostEvent } from "../lib/api";
import { api } from "../lib/api";

interface Props {
  campaignId: string;
  sceneId?: string;
  scene?: Scene | null;
}

export function DebugPanel({ campaignId, sceneId, scene }: Props) {
  const [events, setEvents] = useState<GameEvent[]>([]);
  const [contracts, setContracts] = useState<DMContract[]>([]);
  const [costSummary, setCostSummary] = useState<CostSummaryResponse | null>(null);
  const [costEvents, setCostEvents] = useState<CostEvent[]>([]);
  const [expanded, setExpanded] = useState<string | null>(null);
  const [tab, setTab] = useState<"events" | "contracts" | "hidden" | "costs">("events");

  useEffect(() => {
    api.getEvents(campaignId).then(setEvents).catch(console.error);
  }, [campaignId]);

  useEffect(() => {
    if (sceneId) {
      api.getActiveContracts(campaignId, sceneId).then(setContracts).catch(console.error);
    }
  }, [campaignId, sceneId]);

  useEffect(() => {
    api.getCostSummary(campaignId).then(setCostSummary).catch(console.error);
    api.getCostEvents(campaignId, 50).then(setCostEvents).catch(console.error);
  }, [campaignId]);

  function refresh() {
    api.getEvents(campaignId).then(setEvents).catch(console.error);
    api.getCostSummary(campaignId).then(setCostSummary).catch(console.error);
    api.getCostEvents(campaignId, 50).then(setCostEvents).catch(console.error);
  }

  return (
    <div className="h-full flex flex-col text-xs">
      <div className="flex items-center gap-2 p-2 border-b border-[var(--color-border)]">
        <button
          onClick={() => setTab("events")}
          className={`px-2 py-1 rounded text-xs ${tab === "events" ? "bg-[var(--color-accent)] text-white" : "text-[var(--color-text-muted)]"}`}
        >
          Event Log
        </button>
        <button
          onClick={() => setTab("contracts")}
          className={`px-2 py-1 rounded text-xs ${tab === "contracts" ? "bg-[var(--color-accent)] text-white" : "text-[var(--color-text-muted)]"}`}
        >
          Contracts ({contracts.length})
        </button>
        <button
          onClick={() => setTab("costs")}
          className={`px-2 py-1 rounded text-xs ${tab === "costs" ? "bg-[var(--color-accent)] text-white" : "text-[var(--color-text-muted)]"}`}
        >
          Costs
        </button>
        <button
          onClick={() => setTab("hidden")}
          className={`px-2 py-1 rounded text-xs ${tab === "hidden" ? "bg-[var(--color-accent)] text-white" : "text-[var(--color-text-muted)]"}`}
        >
          Hidden State
        </button>
        <button
          onClick={refresh}
          className="ml-auto text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] text-xs"
        >
          Refresh
        </button>
      </div>

      <div className="flex-1 overflow-y-auto p-2 space-y-1">
        {tab === "events" && (
          <>
            {events.length === 0 && (
              <p className="text-[var(--color-text-muted)] italic">No events yet</p>
            )}
            {events.map((evt) => (
              <div
                key={evt.id}
                className="border border-[var(--color-border)] rounded p-2 cursor-pointer hover:bg-[var(--color-bg-input)]"
                onClick={() => setExpanded(expanded === evt.id ? null : evt.id)}
              >
                <div className="flex items-center justify-between">
                  <span className="font-mono text-[var(--color-accent)]">{evt.type}</span>
                  <span className="text-[var(--color-text-muted)]">
                    {new Date(evt.createdAt).toLocaleTimeString()}
                  </span>
                </div>
                <span className="text-[var(--color-text-muted)]">turn: {evt.turnId}</span>
                {expanded === evt.id && (
                  <pre className="mt-2 text-[var(--color-text-primary)] whitespace-pre-wrap overflow-x-auto bg-[var(--color-bg-primary)] p-2 rounded">
                    {JSON.stringify(evt.payload, null, 2)}
                  </pre>
                )}
              </div>
            ))}
          </>
        )}

        {tab === "contracts" && (
          <div className="space-y-2">
            {contracts.length === 0 && (
              <p className="text-[var(--color-text-muted)] italic">No active contracts</p>
            )}
            {contracts.map((c) => (
              <div key={c.id} className="border border-[var(--color-border)] rounded p-2">
                <div className="font-mono text-[var(--color-dm)]">{c.scope}</div>
                <div className="text-[var(--color-text-muted)]">Expires: {c.expiresOn}</div>
                {c.proposedChecks?.map((pc, i) => (
                  <div key={i} className="mt-1 text-[var(--color-text-primary)]">
                    {pc.ability}{pc.skill ? ` (${pc.skill})` : ""}{pc.dc ? ` DC ${pc.dc}` : ""} — {pc.difficulty}
                  </div>
                ))}
                {c.caveats?.length > 0 && (
                  <div className="text-[var(--color-text-muted)] mt-1">Caveats: {c.caveats.join(", ")}</div>
                )}
              </div>
            ))}
          </div>
        )}

        {tab === "costs" && (
          <div className="space-y-3">
            {costSummary && (
              <div className="border border-[var(--color-border)] rounded p-2">
                <h3 className="font-semibold text-[var(--color-narrator)] mb-2">Session Total</h3>
                <div className="grid grid-cols-2 gap-1">
                  <span className="text-[var(--color-text-muted)]">Cost:</span>
                  <span className="text-[var(--color-text-primary)] font-mono">${costSummary.total.totalCostUsd.toFixed(6)}</span>
                  <span className="text-[var(--color-text-muted)]">Calls:</span>
                  <span className="text-[var(--color-text-primary)] font-mono">{costSummary.total.callCount}</span>
                  <span className="text-[var(--color-text-muted)]">Input tokens:</span>
                  <span className="text-[var(--color-text-primary)] font-mono">{costSummary.total.totalInputTokens.toLocaleString()}</span>
                  <span className="text-[var(--color-text-muted)]">Output tokens:</span>
                  <span className="text-[var(--color-text-primary)] font-mono">{costSummary.total.totalOutputTokens.toLocaleString()}</span>
                </div>
              </div>
            )}

            {costSummary && costSummary.byUseCase && Object.keys(costSummary.byUseCase).length > 0 && (
              <div className="border border-[var(--color-border)] rounded p-2">
                <h3 className="font-semibold text-[var(--color-narrator)] mb-2">By Use Case</h3>
                <table className="w-full">
                  <thead>
                    <tr className="text-[var(--color-text-muted)]">
                      <th className="text-left">Use Case</th>
                      <th className="text-right">Calls</th>
                      <th className="text-right">Cost</th>
                    </tr>
                  </thead>
                  <tbody>
                    {Object.entries(costSummary.byUseCase).map(([uc, s]) => (
                      <tr key={uc}>
                        <td className="text-[var(--color-text-primary)] font-mono">{uc}</td>
                        <td className="text-right text-[var(--color-text-primary)] font-mono">{s.callCount}</td>
                        <td className="text-right text-[var(--color-text-primary)] font-mono">${s.totalCostUsd.toFixed(6)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            <div>
              <h3 className="font-semibold text-[var(--color-narrator)] mb-2">Recent Events</h3>
              {costEvents.length === 0 && (
                <p className="text-[var(--color-text-muted)] italic">No cost events yet</p>
              )}
              {costEvents.map((evt) => (
                <div
                  key={evt.id}
                  className="border border-[var(--color-border)] rounded p-2 mb-1 cursor-pointer hover:bg-[var(--color-bg-input)]"
                  onClick={() => setExpanded(expanded === evt.id ? null : evt.id)}
                >
                  <div className="flex items-center justify-between">
                    <span className="font-mono text-[var(--color-accent)]">{evt.useCase}</span>
                    <span className={`font-mono ${evt.success ? "text-green-500" : "text-red-500"}`}>
                      ${evt.costUsd.toFixed(6)}
                    </span>
                  </div>
                  <div className="text-[var(--color-text-muted)]">
                    {evt.provider}:{evt.model} · {evt.latencyMs}ms
                  </div>
                  {expanded === evt.id && (
                    <div className="mt-2 text-[var(--color-text-primary)] bg-[var(--color-bg-primary)] p-2 rounded font-mono">
                      <div>Input: {evt.inputTokens.toLocaleString()} tokens</div>
                      <div>Output: {evt.outputTokens.toLocaleString()} tokens</div>
                      <div>Time: {new Date(evt.createdAt).toLocaleString()}</div>
                      {evt.errorType && <div className="text-red-500">Error: {evt.errorType}</div>}
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>
        )}

        {tab === "hidden" && scene && (
          <div className="space-y-3">
            {scene.visibleFacts && scene.visibleFacts.length > 0 && (
              <div>
                <h3 className="font-semibold text-[var(--color-narrator)] mb-1">Visible Facts</h3>
                {scene.visibleFacts.map((f, i) => (
                  <p key={i} className="text-[var(--color-text-primary)]">{f}</p>
                ))}
              </div>
            )}
            <div>
              <h3 className="font-semibold text-[var(--color-text-muted)] mb-1">Scene: {scene.title}</h3>
              <p className="text-[var(--color-text-muted)]">ID: {scene.id}</p>
              <p className="text-[var(--color-text-muted)]">Zones: {(scene.zones ?? []).length}</p>
              <p className="text-[var(--color-text-muted)]">Entities: {(scene.entities ?? []).length}</p>
              <p className="text-[var(--color-text-muted)]">Objects: {scene.objects.length}</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
