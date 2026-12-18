import { useEffect, useState, useRef } from "react";
import { api } from "../lib/api";
import type { Campaign, PlayerCharacter, DevSceneInfo, UsageSummary } from "../lib/api";
import { getAuthToken } from "../lib/api";
import { CharacterBuilder } from "./CharacterBuilder";
import { AdventureBuilder } from "./AdventureBuilder";
import { AdventureWizard } from "./AdventureWizard";
import { RestartButton } from "./RestartButton";

interface Props {
  onSelect: (campaignId: string, characterId: string) => void;
}

type View = { kind: "list" } | { kind: "char-builder"; campaignId: string; scenes: DevSceneInfo[] } | { kind: "adventure-builder" } | { kind: "adventure-wizard" };

export function CampaignSelect({ onSelect }: Props) {
  const [campaigns, setCampaigns] = useState<Campaign[]>([]);
  const [characters, setCharacters] = useState<Record<string, PlayerCharacter[]>>({});
  const [loading, setLoading] = useState(true);
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [view, setView] = useState<View>({ kind: "list" });
  const [usage, setUsage] = useState<UsageSummary | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  async function loadCampaigns() {
    setLoading(true);
    setError(null);
    try {
      const camps = await api.listCampaigns();
      setCampaigns(camps);
      const charMap: Record<string, PlayerCharacter[]> = {};
      for (const c of camps) {
        charMap[c.id] = await api.getCharacters(c.id);
      }
      setCharacters(charMap);
      if (getAuthToken()) {
        try { setUsage(await api.getUsageSummary()); } catch { /* not critical */ }
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load campaigns");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadCampaigns();
  }, []);

  async function handleImport() {
    const input = fileRef.current;
    if (!input?.files?.length) return;
    setImporting(true);
    setError(null);
    try {
      const text = await input.files[0].text();
      const module = JSON.parse(text);
      await api.importModule(module);
      input.value = "";
      await loadCampaigns();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Import failed");
    } finally {
      setImporting(false);
    }
  }

  async function handleNewCharacter(campaignId: string) {
    try {
      const scenes = await api.devListScenes(campaignId);
      setView({ kind: "char-builder", campaignId, scenes });
    } catch (e) {
      setError(e instanceof Error ? e.message : "Failed to load scenes");
    }
  }

  function handleCharacterCreated(characterId: string) {
    if (view.kind === "char-builder") {
      onSelect(view.campaignId, characterId);
    }
  }

  async function handleAdventureCreated() {
    setView({ kind: "list" });
    await loadCampaigns();
  }

  if (view.kind === "char-builder") {
    return (
      <CharacterBuilder
        campaignId={view.campaignId}
        scenes={view.scenes}
        onCreated={handleCharacterCreated}
        onCancel={() => setView({ kind: "list" })}
      />
    );
  }

  if (view.kind === "adventure-wizard") {
    return (
      <AdventureWizard
        onCreated={handleAdventureCreated}
        onCancel={() => setView({ kind: "list" })}
      />
    );
  }

  if (view.kind === "adventure-builder") {
    return (
      <AdventureBuilder
        onCreated={handleAdventureCreated}
        onCancel={() => setView({ kind: "list" })}
      />
    );
  }

  if (loading) {
    return (
      <div className="h-screen flex items-center justify-center text-[var(--color-text-muted)]">
        Loading campaigns...
      </div>
    );
  }

  return (
    <div className="min-h-screen flex flex-col items-center justify-center gap-8 p-8">
      <div className="text-center">
        <h1 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2">
          Referee Loop
        </h1>
        <p className="text-sm text-[var(--color-text-muted)]">
          Select a campaign to play, or import a module to get started.
        </p>
      </div>

      {usage && (
        <div className="text-xs text-[var(--color-text-muted)] flex gap-4">
          <span>{usage.today.adventure_action ?? 0} / {usage.limits.adventureActionsDay} actions today</span>
          <span>{usage.today.dm_inquiry ?? 0} / {usage.limits.dmInquiriesDay} inquiries today</span>
        </div>
      )}

      {error && (
        <p className="text-sm text-[var(--color-accent)]">{error}</p>
      )}

      {campaigns.length === 0 ? (
        <p className="text-[var(--color-text-muted)]">
          No campaigns found. Import a module to create one.
        </p>
      ) : (
        <div className="w-full max-w-md flex flex-col gap-4">
          {campaigns.map((camp) => {
            const chars = characters[camp.id] ?? [];
            return (
              <div
                key={camp.id}
                className="border border-[var(--color-border)] rounded-lg p-4 bg-[var(--color-bg-panel)]"
              >
                <h2 className="font-bold text-[var(--color-text-primary)]">
                  {camp.title}
                </h2>
                <p className="text-xs text-[var(--color-text-muted)] mb-3">
                  {camp.genre} / {camp.ruleset}
                </p>
                <div className="flex flex-col gap-2">
                  {chars.map((ch) => (
                    <button
                      key={ch.id}
                      onClick={() => onSelect(camp.id, ch.id)}
                      className="text-left px-3 py-2 rounded border border-[var(--color-border)] hover:border-[var(--color-accent)] hover:bg-[var(--color-bg-surface)] transition-colors"
                    >
                      <span className="font-medium text-[var(--color-text-primary)]">
                        {ch.name}
                      </span>
                      <span className="text-xs text-[var(--color-text-muted)] ml-2">
                        Lv{ch.level} {ch.ancestry} {ch.className}
                      </span>
                    </button>
                  ))}
                  <button
                    onClick={() => handleNewCharacter(camp.id)}
                    className="text-left px-3 py-2 rounded border border-dashed border-[var(--color-border)] hover:border-[var(--color-accent)] text-sm text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] transition-colors"
                  >
                    + New Character
                  </button>
                  <RestartButton campaignId={camp.id} onRestarted={loadCampaigns} />
                </div>
              </div>
            );
          })}
        </div>
      )}

      <div className="flex flex-col items-center gap-3">
        <div className="flex gap-3">
          <button
            onClick={() => setView({ kind: "adventure-wizard" })}
            className="px-4 py-2 rounded bg-[var(--color-accent)] text-[var(--color-bg-main)] text-sm font-medium hover:opacity-90 transition-colors"
          >
            Create with AI
          </button>
          <button
            onClick={() => setView({ kind: "adventure-builder" })}
            className="px-4 py-2 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] text-sm font-medium hover:border-[var(--color-accent)] hover:text-[var(--color-text-primary)] transition-colors"
          >
            Manual Builder
          </button>
        </div>
        <div className="flex items-center gap-3">
          <span className="text-xs text-[var(--color-text-muted)]">or import JSON:</span>
          <input
            ref={fileRef}
            type="file"
            accept=".json"
            onChange={handleImport}
            className="text-sm text-[var(--color-text-muted)]"
          />
          {importing && (
            <span className="text-xs text-[var(--color-text-muted)]">Importing...</span>
          )}
        </div>
      </div>
    </div>
  );
}
