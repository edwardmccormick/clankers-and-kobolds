import { useState } from "react";
import { CampaignSelect } from "./components/CampaignSelect";
import { AuthPage } from "./components/AuthPage";
import { ScenePanel } from "./components/ScenePanel";
import { GMChatPanel } from "./components/GMChatPanel";
import { ContractsPanel } from "./components/ContractsPanel";
import { CharacterPanel } from "./components/CharacterPanel";
import { EntitiesPanel } from "./components/EntitiesPanel";
import { ChatPanel } from "./components/ChatPanel";
import { DebugPanel } from "./components/DebugPanel";
import { DevToolsPanel } from "./components/DevToolsPanel";
import { RestartButton } from "./components/RestartButton";
import { useGameState } from "./lib/useGameState";
import { useAuth } from "./lib/useAuth";
import type { AuthUser } from "./lib/api";

function GameView({
  campaignId,
  characterId,
  onBack,
  onRestarted,
  user,
  onLogout,
}: {
  campaignId: string;
  characterId: string;
  onBack: () => void;
  onRestarted: () => void;
  user: AuthUser | null;
  onLogout: () => void;
}) {
  const { campaign, character, scene, loading, error, refreshAfterTurn } =
    useGameState(campaignId, characterId);
  const [showDebug, setShowDebug] = useState(false);
  const [turnBusy, setTurnBusy] = useState(false);
  const [debugTab, setDebugTab] = useState<"log" | "tools">("tools");

  if (loading) {
    return (
      <div className="h-screen flex items-center justify-center text-[var(--color-text-muted)]">
        Loading...
      </div>
    );
  }

  if (error) {
    return (
      <div className="h-screen flex flex-col items-center justify-center gap-2">
        <p className="text-[var(--color-accent)]">Failed to load game state</p>
        <p className="text-sm text-[var(--color-text-muted)]">{error}</p>
        <button
          onClick={onBack}
          className="mt-4 text-sm px-4 py-2 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
        >
          Back to Campaigns
        </button>
      </div>
    );
  }

  return (
    <div className="h-screen flex flex-col">
      <header className="bg-[var(--color-bg-panel)] border-b border-[var(--color-border)] px-6 py-3 flex items-center justify-between">
        <div className="flex items-center gap-4">
          <button
            onClick={onBack}
            className="text-xs px-3 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
          >
            Menu
          </button>
          <div>
            <h1 className="text-lg font-bold text-[var(--color-text-primary)]">
              Referee Loop
            </h1>
            <p className="text-sm text-[var(--color-text-muted)]">
              {campaign?.title ?? "No campaign"}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3">
          {user && (
            <span className="text-xs text-[var(--color-text-muted)]">
              {user.displayName}
            </span>
          )}
          {user && (
            <button
              onClick={onLogout}
              className="text-xs px-3 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
            >
              Logout
            </button>
          )}
          {/* Not during a turn: it would finish into the restarted world. */}
          <RestartButton campaignId={campaignId} onRestarted={onRestarted} disabled={turnBusy} />
          <button
            onClick={() => setShowDebug(!showDebug)}
            className={`text-xs px-3 py-1 rounded border ${showDebug ? "border-[var(--color-accent)] text-[var(--color-accent)]" : "border-[var(--color-border)] text-[var(--color-text-muted)]"}`}
          >
            {showDebug ? "Hide Debug" : "Debug"}
          </button>
        </div>
      </header>

      <div className="flex-1 flex min-h-0">
        <aside className="w-72 shrink-0 border-r border-[var(--color-border)] overflow-y-auto flex flex-col divide-y divide-[var(--color-border)]">
          <div className="p-4">
            <h2 className="text-xs font-bold uppercase tracking-widest text-[var(--color-accent)] mb-3">
              Scene
            </h2>
            <ScenePanel scene={scene} character={character} />
          </div>
          {campaign && character && scene && (
            <div className="p-4">
              <GMChatPanel
                campaignId={campaign.id}
                characterId={character.id}
                sceneId={scene.id}
              />
            </div>
          )}
          {campaign && scene && (
            <div className="p-4">
              <ContractsPanel
                campaignId={campaign.id}
                sceneId={scene.id}
              />
            </div>
          )}
          <div className="p-4">
            <h2 className="text-xs font-bold uppercase tracking-widest text-[var(--color-accent)] mb-3">
              Character
            </h2>
            <CharacterPanel character={character} />
          </div>
          <div className="p-4">
            <h2 className="text-xs font-bold uppercase tracking-widest text-[var(--color-accent)] mb-3">
              Entities
            </h2>
            <EntitiesPanel entities={scene?.entities ?? []} />
          </div>
        </aside>

        <main className="flex-1 min-w-0">
          {campaign && character && scene && (
            <ChatPanel
              campaignId={campaign.id}
              characterId={character.id}
              sceneId={scene.id}
              showDebug={showDebug}
              onTurnSubmitted={refreshAfterTurn}
              onBusyChange={setTurnBusy}
              campaign={campaign}
              scene={scene}
              character={character}
            />
          )}
        </main>

        {showDebug && campaign && (
          <aside className="w-80 shrink-0 border-l border-[var(--color-border)] bg-[var(--color-bg-panel)] flex flex-col">
            <div className="flex border-b border-[var(--color-border)]">
              <button
                onClick={() => setDebugTab("tools")}
                className={`flex-1 px-3 py-2 text-xs font-medium ${debugTab === "tools" ? "text-[var(--color-accent)] border-b-2 border-[var(--color-accent)]" : "text-[var(--color-text-muted)]"}`}
              >
                Dev Tools
              </button>
              <button
                onClick={() => setDebugTab("log")}
                className={`flex-1 px-3 py-2 text-xs font-medium ${debugTab === "log" ? "text-[var(--color-accent)] border-b-2 border-[var(--color-accent)]" : "text-[var(--color-text-muted)]"}`}
              >
                Event Log
              </button>
            </div>
            <div className="flex-1 min-h-0 overflow-y-auto">
              {debugTab === "log" ? (
                <DebugPanel campaignId={campaign.id} sceneId={scene?.id} scene={scene} />
              ) : (
                character && scene && (
                  <DevToolsPanel
                    campaignId={campaign.id}
                    characterId={character.id}
                    character={character}
                    entities={scene.entities ?? []}
                    onStateChanged={refreshAfterTurn}
                  />
                )
              )}
            </div>
          </aside>
        )}
      </div>
    </div>
  );
}

function App() {
  const { user, loading, error, login, register, logout } = useAuth();
  const [guest, setGuest] = useState(false);
  const [run, setRun] = useState(0); // a new key reloads every panel after a restart
  const [selected, setSelected] = useState<{
    campaignId: string;
    characterId: string;
  } | null>(null);

  if (loading) {
    return (
      <div className="h-screen flex items-center justify-center text-[var(--color-text-muted)]">
        Loading...
      </div>
    );
  }

  if (!user && !guest) {
    return (
      <AuthPage
        onLogin={async (email, password) => {
          if (!email && !password) {
            setGuest(true);
            return;
          }
          await login(email, password);
        }}
        onRegister={register}
        error={error}
      />
    );
  }

  if (!selected) {
    return (
      <CampaignSelect
        onSelect={(campaignId, characterId) =>
          setSelected({ campaignId, characterId })
        }
      />
    );
  }

  return (
    <GameView
      key={run}
      campaignId={selected.campaignId}
      characterId={selected.characterId}
      onBack={() => setSelected(null)}
      onRestarted={() => setRun((n) => n + 1)}
      user={user}
      onLogout={() => {
        logout();
        setGuest(false);
        setSelected(null);
      }}
    />
  );
}

export default App;
