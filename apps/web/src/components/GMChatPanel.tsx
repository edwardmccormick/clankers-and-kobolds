import { useState, useRef } from "react";
import type { GMChatResponse } from "../lib/api";
import { api } from "../lib/api";

interface Props {
  campaignId: string;
  characterId: string;
  sceneId: string;
}

interface Exchange {
  question: string;
  response: GMChatResponse;
}

export function GMChatPanel({ campaignId, characterId, sceneId }: Props) {
  const [question, setQuestion] = useState("");
  const [loading, setLoading] = useState(false);
  const [exchanges, setExchanges] = useState<Exchange[]>([]);
  const [collapsed, setCollapsed] = useState(true);
  const inputRef = useRef<HTMLInputElement>(null);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!question.trim() || loading) return;

    const q = question.trim();
    setQuestion("");
    setLoading(true);

    try {
      const resp = await api.askGM({
        campaignId,
        characterId,
        sceneId,
        question: q,
      });
      setExchanges((prev) => [...prev, { question: q, response: resp }]);
    } catch (err) {
      setExchanges((prev) => [
        ...prev,
        {
          question: q,
          response: {
            response: `Error: ${err instanceof Error ? err.message : "Unknown error"}`,
          },
        },
      ]);
    } finally {
      setLoading(false);
      inputRef.current?.focus();
    }
  }

  return (
    <div>
      <button
        onClick={() => setCollapsed(!collapsed)}
        className="w-full flex items-center justify-between text-left text-xs text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] transition-colors"
      >
        <span>Ask the GM</span>
        <span className="text-[10px]">{collapsed ? "+" : "−"}</span>
      </button>

      {!collapsed && (
        <div className="mt-2 space-y-2">
          {exchanges.map((ex, i) => (
            <div key={i} className="text-xs space-y-1">
              <p className="text-[var(--color-text-muted)] italic">
                &ldquo;{ex.question}&rdquo;
              </p>
              <p className="text-[var(--color-dm)]">{ex.response.response}</p>
              {ex.response.mechanicalHint && (
                <p className="text-[var(--color-dice)] text-[10px]">
                  ⚙ {ex.response.mechanicalHint}
                </p>
              )}
              {ex.response.suggestedAction && (
                <p className="text-[var(--color-text-muted)] text-[10px]">
                  → {ex.response.suggestedAction}
                </p>
              )}
            </div>
          ))}

          <form onSubmit={handleSubmit} className="flex gap-1">
            <input
              ref={inputRef}
              type="text"
              value={question}
              onChange={(e) => setQuestion(e.target.value)}
              placeholder={loading ? "Thinking..." : "Ask a question..."}
              disabled={loading}
              className="flex-1 bg-[var(--color-bg-main)] border border-[var(--color-border)] rounded px-2 py-1 text-xs text-[var(--color-text-primary)] placeholder:text-[var(--color-text-muted)] focus:outline-none focus:border-[var(--color-accent)] disabled:opacity-50"
            />
            <button
              type="submit"
              disabled={loading || !question.trim()}
              className="px-2 py-1 text-xs rounded bg-[var(--color-accent)] text-white disabled:opacity-50 hover:opacity-90"
            >
              Ask
            </button>
          </form>
        </div>
      )}
    </div>
  );
}
