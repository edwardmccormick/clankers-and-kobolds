import { useState, useRef } from "react";
import { generateAdventure } from "../lib/api";
import type { GenerateProgressEvent } from "../lib/api";
import { AdventureBuilder } from "./AdventureBuilder";
import type { ModuleData } from "./AdventureBuilder";

interface Props {
  onCreated: () => void;
  onCancel: () => void;
}

type Step =
  | { kind: "prompt" }
  | { kind: "generating"; progress: GenerateProgressEvent[] }
  | { kind: "editor"; module: ModuleData };

export function AdventureWizard({ onCreated, onCancel }: Props) {
  const [step, setStep] = useState<Step>({ kind: "prompt" });
  const [prompt, setPrompt] = useState("");
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  function handleGenerate() {
    if (!prompt.trim()) return;
    setError(null);
    setStep({ kind: "generating", progress: [] });

    abortRef.current = generateAdventure(
      prompt.trim(),
      (evt) => {
        setStep((prev) => {
          if (prev.kind !== "generating") return prev;
          return { kind: "generating", progress: [...prev.progress, evt] };
        });
      },
      (module) => {
        setStep({ kind: "editor", module: module as ModuleData });
      },
      (err) => {
        setError(err);
        setStep({ kind: "prompt" });
      },
    );
  }

  function handleAbort() {
    abortRef.current?.abort();
    setStep({ kind: "prompt" });
  }

  if (step.kind === "editor") {
    return (
      <AdventureBuilder
        onCreated={onCreated}
        onCancel={onCancel}
        initialModule={step.module}
      />
    );
  }

  if (step.kind === "generating") {
    const latest = step.progress[step.progress.length - 1];
    return (
      <div className="h-screen flex flex-col items-center justify-center gap-6 p-8">
        <h1 className="text-xl font-bold text-[var(--color-text-primary)]">
          Generating Adventure...
        </h1>

        <div className="w-full max-w-md">
          <div className="h-2 bg-[var(--color-bg-surface)] rounded-full overflow-hidden">
            <div
              className="h-full bg-[var(--color-accent)] transition-all duration-500"
              style={{ width: `${latest?.progress ?? 0}%` }}
            />
          </div>
          <p className="mt-2 text-sm text-[var(--color-text-muted)] text-center">
            {latest?.message ?? "Starting..."}
          </p>
          {latest?.batchIdx != null && latest?.batchTotal != null && (
            <p className="text-xs text-[var(--color-text-muted)] text-center mt-1">
              Batch {latest.batchIdx} of {latest.batchTotal}
            </p>
          )}
        </div>

        <div className="w-full max-w-md max-h-40 overflow-y-auto text-xs text-[var(--color-text-muted)] bg-[var(--color-bg-panel)] rounded p-3 border border-[var(--color-border)]">
          {step.progress.map((p, i) => (
            <div key={i}>
              <span className="text-[var(--color-accent)]">[{p.stage}]</span> {p.message}
            </div>
          ))}
        </div>

        <button
          onClick={handleAbort}
          className="text-xs px-3 py-1 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
        >
          Cancel
        </button>
      </div>
    );
  }

  return (
    <div className="h-screen flex flex-col items-center justify-center gap-6 p-8">
      <div className="text-center">
        <h1 className="text-xl font-bold text-[var(--color-text-primary)] mb-2">
          Create with AI
        </h1>
        <p className="text-sm text-[var(--color-text-muted)] max-w-lg">
          Describe the adventure you want and AI will generate a complete module
          with scenes, NPCs, encounters, and more. You can edit everything before importing.
        </p>
      </div>

      {error && (
        <p className="text-sm text-[var(--color-accent)] max-w-md text-center">{error}</p>
      )}

      <div className="w-full max-w-lg">
        <textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          rows={6}
          placeholder="A haunted mine beneath a frontier town. The miners broke through into ancient dwarven ruins and unleashed something. The party starts in the tavern, hears rumors, investigates the mine entrance, explores the upper tunnels, then descends into the dwarven halls where a shadow dragon lurks..."
          className="w-full px-4 py-3 rounded-lg border border-[var(--color-border)] bg-[var(--color-bg-surface)] text-[var(--color-text-primary)] text-sm resize-none focus:outline-none focus:border-[var(--color-accent)]"
        />
      </div>

      <div className="flex gap-3">
        <button
          onClick={onCancel}
          className="text-xs px-4 py-2 rounded border border-[var(--color-border)] text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)]"
        >
          Back
        </button>
        <button
          onClick={handleGenerate}
          disabled={!prompt.trim()}
          className="px-6 py-2 rounded bg-[var(--color-accent)] text-[var(--color-bg-main)] text-sm font-medium hover:opacity-90 disabled:opacity-50"
        >
          Generate Adventure
        </button>
      </div>
    </div>
  );
}
