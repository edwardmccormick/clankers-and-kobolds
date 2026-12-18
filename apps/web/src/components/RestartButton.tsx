import { useState } from "react";
import { api } from "../lib/api";

interface Props {
  campaignId: string;
  onRestarted: () => void;
  disabled?: boolean;
}

const base = "text-xs px-3 py-1 rounded border disabled:opacity-40 disabled:cursor-not-allowed";
const muted = `${base} border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]`;

/** Puts the whole campaign back to the beginning, after a confirming click. */
export function RestartButton({ campaignId, onRestarted, disabled = false }: Props) {
  const [confirming, setConfirming] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleRestart() {
    setBusy(true);
    setError(null);
    try {
      await api.restartCampaign(campaignId);
      setConfirming(false);
      onRestarted();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Restart failed");
    } finally {
      setBusy(false);
    }
  }

  if (!confirming) {
    return (
      <button onClick={() => setConfirming(true)} disabled={disabled} className={muted}>
        Restart adventure
      </button>
    );
  }

  return (
    <div className="flex items-center gap-2 flex-wrap">
      <span className="text-xs text-[var(--color-text-muted)]">
        {error ?? "Reset the world and every character in it?"}
      </span>
      <button
        onClick={handleRestart}
        disabled={busy || disabled}
        className={`${base} border-[var(--color-accent)] text-[var(--color-accent)]`}
      >
        {busy ? "Restarting..." : "Yes, restart"}
      </button>
      <button onClick={() => { setConfirming(false); setError(null); }} disabled={busy} className={muted}>
        Cancel
      </button>
    </div>
  );
}
