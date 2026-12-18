import { useState, useRef, useEffect, useMemo } from "react";
import type { GameMessage, SubmitTurnRequest, SuggestedAction, Scene, PlayerCharacter, Campaign } from "../lib/api";
import { api } from "../lib/api";

const SPEAKER_STYLES: Record<string, { color: string; label: string }> = {
  narrator: { color: "var(--color-narrator)", label: "Narrator" },
  dm: { color: "var(--color-dm)", label: "Dungeon Master" },
  npc: { color: "var(--color-npc)", label: "" },
  dice: { color: "var(--color-dice)", label: "Dice" },
  rules: { color: "var(--color-rules)", label: "Rules" },
  player: { color: "var(--color-text-primary)", label: "You" },
  debug: { color: "var(--color-debug)", label: "Debug" },
  system: { color: "var(--color-text-muted)", label: "System" },
};

interface Props {
  campaignId: string;
  characterId: string;
  sceneId: string;
  showDebug?: boolean;
  onTurnSubmitted?: () => void;
  onBusyChange?: (busy: boolean) => void;
  campaign?: Campaign | null;
  scene?: Scene | null;
  character?: PlayerCharacter | null;
}

export function ChatPanel({
  campaignId,
  characterId,
  sceneId,
  showDebug = false,
  onTurnSubmitted,
  onBusyChange,
  campaign,
  scene,
  character,
}: Props) {
  const [messages, setMessages] = useState<GameMessage[]>([]);
  const [say, setSay] = useState("");
  const [doAction, setDoAction] = useState("");
  const [ask, setAsk] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [history, setHistory] = useState<{ say: string; do: string }[]>([]);
  const [historyIndex, setHistoryIndex] = useState(-1);
  const [suggestions, setSuggestions] = useState<SuggestedAction[]>([]);
  const [quotaWarning, setQuotaWarning] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const scrollRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    api.getMessages(campaignId).then(setMessages).catch(console.error);
  }, [campaignId]);

  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight;
    }
  }, [messages]);

  useEffect(() => {
    onBusyChange?.(submitting);
  }, [submitting, onBusyChange]);

  // The server refuses to act in a scene the character has left, e.g. after
  // someone else restarted. Catch up, and keep what the player typed.
  async function catchUp() {
    setNotice("The adventure has moved on since this screen loaded, so nothing happened. You're up to date now.");
    onTurnSubmitted?.();
    await api.getMessages(campaignId).then(setMessages).catch(console.error);
  }

  const hasAskOnly = ask.trim() && !say.trim() && !doAction.trim();
  const hasTurnInput = say.trim() || doAction.trim();

  async function handleSubmitTurn() {
    if (!hasTurnInput) return;
    setSubmitting(true);
    setSuggestions([]);
    setNotice(null);
    try {
      const req: SubmitTurnRequest = {
        campaignId,
        characterId,
        sceneId,
        say: say || undefined,
        do: doAction || undefined,
      };
      const resp = await api.submitTurn(req);
      setMessages((prev) => [...prev, ...resp.messages]);
      setHistory((prev) => [{ say, do: doAction }, ...prev]);
      setHistoryIndex(-1);
      setSay("");
      setDoAction("");
      setAsk("");
      onTurnSubmitted?.();
    } catch (e) {
      const msg = e instanceof Error ? e.message : "Failed to submit turn";
      if (msg.startsWith("API error: 409")) {
        await catchUp();
      } else if (msg.includes("429")) {
        setQuotaWarning(msg.replace(/^API error: 429 — /, ""));
      } else {
        console.error("Failed to submit turn", e);
      }
    } finally {
      setSubmitting(false);
    }
  }

  async function handleAskDM() {
    if (!ask.trim()) return;
    setSubmitting(true);
    setSuggestions([]);
    setNotice(null);
    try {
      const resp = await api.askDM({
        campaignId,
        characterId,
        sceneId,
        question: ask.trim(),
      });
      setMessages((prev) => [...prev, ...resp.messages]);
      if (resp.suggestedActions?.length) {
        setSuggestions(resp.suggestedActions);
      }
      setAsk("");
    } catch (e) {
      if (e instanceof Error && e.message.startsWith("API error: 409")) {
        await catchUp();
      } else {
        console.error("Failed to ask DM", e);
      }
    } finally {
      setSubmitting(false);
    }
  }

  function handleSubmit() {
    if (hasAskOnly) {
      handleAskDM();
    } else if (hasTurnInput) {
      handleSubmitTurn();
    }
  }

  function handleSuggestionClick(s: SuggestedAction) {
    if (s.actionType === "say") {
      setSay(s.label);
    } else {
      setDoAction(s.label);
    }
    setSuggestions([]);
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === "Enter" && !e.shiftKey && (hasTurnInput || hasAskOnly)) {
      e.preventDefault();
      handleSubmit();
    } else if (e.key === "ArrowUp" && history.length > 0) {
      e.preventDefault();
      const next = Math.min(historyIndex + 1, history.length - 1);
      setHistoryIndex(next);
      setSay(history[next].say);
      setDoAction(history[next].do);
    } else if (e.key === "ArrowDown") {
      e.preventDefault();
      if (historyIndex <= 0) {
        setHistoryIndex(-1);
        setSay("");
        setDoAction("");
      } else {
        const next = historyIndex - 1;
        setHistoryIndex(next);
        setSay(history[next].say);
        setDoAction(history[next].do);
      }
    }
  }

  const visibleMessages = showDebug
    ? messages
    : messages.filter((m) => m.visibility === "player");

  const preamble = useMemo(() => {
    if (!scene || !character || !campaign) return null;

    const intro = campaign.preamble || `Welcome to ${campaign.title}.`;
    const backstory = character.backstory || "";
    const prompt = `How do you find yourself here at ${scene.title}, ${character.name}?`;

    return { intro, backstory, prompt };
  }, [scene, character, campaign]);

  return (
    <div className="flex flex-col h-full">
      <div ref={scrollRef} className="flex-1 overflow-y-auto p-4 space-y-3">
        {visibleMessages.length === 0 && preamble ? (
          <div className="space-y-4 py-4">
            <div className="text-sm">
              <span className="font-semibold text-xs uppercase tracking-wider mr-2" style={{ color: "var(--color-narrator)" }}>
                Narrator:
              </span>
              <span className="text-[var(--color-text-primary)]">{preamble.intro}</span>
            </div>
            {preamble.backstory && (
              <div className="text-sm">
                <span className="font-semibold text-xs uppercase tracking-wider mr-2" style={{ color: "var(--color-narrator)" }}>
                  Narrator:
                </span>
                <span className="text-[var(--color-text-primary)] italic">{preamble.backstory}</span>
              </div>
            )}
            <div className="text-sm">
              <span className="font-semibold text-xs uppercase tracking-wider mr-2" style={{ color: "var(--color-dm)" }}>
                Dungeon Master:
              </span>
              <span className="text-[var(--color-text-primary)]">{preamble.prompt}</span>
            </div>
          </div>
        ) : visibleMessages.length === 0 ? (
          <div className="text-sm text-[var(--color-text-muted)] italic text-center py-8">
            Begin your adventure...
          </div>
        ) : (
          visibleMessages.map((msg) => (
            <MessageBubble key={msg.id} message={msg} />
          ))
        )}
      </div>

      {notice && (
        <div role="status" className="mx-4 mt-2 p-3 rounded bg-amber-900/30 border border-amber-700 text-amber-300 text-sm">
          {notice}
        </div>
      )}

      {quotaWarning && (
        <div className="mx-4 mt-2 p-3 rounded bg-amber-900/30 border border-amber-700 text-amber-300 text-sm flex items-center justify-between">
          <span>{quotaWarning}</span>
          <button onClick={() => setQuotaWarning(null)} className="text-amber-400 hover:text-amber-200 ml-2 text-xs">Dismiss</button>
        </div>
      )}

      <div className="border-t border-[var(--color-border)] p-4 space-y-3">
        <div className="flex items-center gap-2">
          <label className="text-sm font-semibold text-[var(--color-narrator)] w-10 shrink-0">
            Say:
          </label>
          <input
            type="text"
            value={say}
            onChange={(e) => setSay(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="What does your character say?"
            disabled={submitting}
            className="flex-1 bg-[var(--color-bg-input)] text-[var(--color-text-primary)] border border-[var(--color-border)] rounded px-3 py-2 text-sm placeholder:text-[var(--color-text-muted)] focus:outline-none focus:border-[var(--color-accent)] disabled:opacity-50"
          />
        </div>

        <div className="flex items-center gap-2">
          <label className="text-sm font-semibold text-[var(--color-accent)] w-10 shrink-0">
            Do:
          </label>
          <input
            type="text"
            value={doAction}
            onChange={(e) => setDoAction(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="What does your character do?"
            disabled={submitting}
            className="flex-1 bg-[var(--color-bg-input)] text-[var(--color-text-primary)] border border-[var(--color-border)] rounded px-3 py-2 text-sm placeholder:text-[var(--color-text-muted)] focus:outline-none focus:border-[var(--color-accent)] disabled:opacity-50"
          />
        </div>

        <div className="flex items-center gap-2">
          <label className="text-sm font-semibold text-[var(--color-dm)] w-10 shrink-0">
            Ask:
          </label>
          <input
            type="text"
            value={ask}
            onChange={(e) => setAsk(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Ask the DM a clarifying question..."
            disabled={submitting}
            className="flex-1 bg-[var(--color-bg-input)] text-[var(--color-text-primary)] border border-[var(--color-border)] rounded px-3 py-2 text-sm placeholder:text-[var(--color-text-muted)] focus:outline-none focus:border-[var(--color-dm)] disabled:opacity-50"
          />
        </div>

        {suggestions.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {suggestions.map((s, i) => (
              <button
                key={i}
                onClick={() => handleSuggestionClick(s)}
                className="text-xs px-2 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] hover:border-[var(--color-accent)] transition-colors"
                title={s.description}
              >
                {s.label}
              </button>
            ))}
          </div>
        )}

        <button
          onClick={handleSubmit}
          disabled={(!hasTurnInput && !hasAskOnly) || submitting}
          className="w-full bg-[var(--color-accent)] text-white font-semibold py-2 rounded text-sm hover:brightness-110 disabled:opacity-40 disabled:cursor-not-allowed transition"
        >
          {submitting
            ? "Submitting..."
            : hasAskOnly
              ? "Ask DM"
              : "Submit Turn"}
        </button>
      </div>
    </div>
  );
}

function MessageBubble({ message }: { message: GameMessage }) {
  const style = SPEAKER_STYLES[message.speaker] ?? SPEAKER_STYLES.system;
  const label = message.speakerName || style.label;

  return (
    <div
      className={`text-sm ${message.speaker === "debug" ? "opacity-60 font-mono text-xs" : ""}`}
    >
      {label && (
        <span className="font-semibold text-xs uppercase tracking-wider mr-2" style={{ color: style.color }}>
          {label}:
        </span>
      )}
      <span className="text-[var(--color-text-primary)]">{message.content}</span>
    </div>
  );
}
