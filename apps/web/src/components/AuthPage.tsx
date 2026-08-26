import { useState } from "react";

interface Props {
  onLogin: (email: string, password: string) => Promise<void>;
  onRegister: (email: string, displayName: string, password: string) => Promise<void>;
  error: string | null;
}

export function AuthPage({ onLogin, onRegister, error }: Props) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [localError, setLocalError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLocalError(null);

    if (mode === "register") {
      if (password !== confirm) {
        setLocalError("Passwords do not match");
        return;
      }
      if (password.length < 8) {
        setLocalError("Password must be at least 8 characters");
        return;
      }
    }

    setSubmitting(true);
    try {
      if (mode === "login") {
        await onLogin(email, password);
      } else {
        await onRegister(email, displayName, password);
      }
    } catch {
      // error handled by parent
    } finally {
      setSubmitting(false);
    }
  };

  const displayError = localError || error;

  return (
    <div className="min-h-screen flex items-center justify-center bg-[var(--color-bg-primary)]">
      <div className="w-full max-w-md p-8 bg-[var(--color-bg-secondary)] rounded-lg border border-[var(--color-border)]">
        <h1 className="text-2xl font-bold text-[var(--color-text-primary)] mb-2 text-center">
          Clankers & Kobolds
        </h1>
        <p className="text-[var(--color-text-muted)] text-center mb-6 text-sm">
          {mode === "login" ? "Sign in to continue" : "Create your account"}
        </p>

        {displayError && (
          <div className="mb-4 p-3 rounded bg-red-900/30 border border-red-700 text-red-300 text-sm">
            {displayError}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label htmlFor="auth-email" className="block text-sm text-[var(--color-text-muted)] mb-1">Email</label>
            <input
              id="auth-email"
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              className="w-full px-3 py-2 rounded bg-[var(--color-bg-input)] border border-[var(--color-border)] text-[var(--color-text-primary)] focus:outline-none focus:border-[var(--color-accent)]"
            />
          </div>

          {mode === "register" && (
            <div>
              <label htmlFor="auth-display-name" className="block text-sm text-[var(--color-text-muted)] mb-1">Display Name</label>
              <input
                id="auth-display-name"
                type="text"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                required
                className="w-full px-3 py-2 rounded bg-[var(--color-bg-input)] border border-[var(--color-border)] text-[var(--color-text-primary)] focus:outline-none focus:border-[var(--color-accent)]"
              />
            </div>
          )}

          <div>
            <label htmlFor="auth-password" className="block text-sm text-[var(--color-text-muted)] mb-1">Password</label>
            <input
              id="auth-password"
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              className="w-full px-3 py-2 rounded bg-[var(--color-bg-input)] border border-[var(--color-border)] text-[var(--color-text-primary)] focus:outline-none focus:border-[var(--color-accent)]"
            />
          </div>

          {mode === "register" && (
            <div>
              <label htmlFor="auth-confirm" className="block text-sm text-[var(--color-text-muted)] mb-1">Confirm Password</label>
              <input
                id="auth-confirm"
                type="password"
                value={confirm}
                onChange={(e) => setConfirm(e.target.value)}
                required
                className="w-full px-3 py-2 rounded bg-[var(--color-bg-input)] border border-[var(--color-border)] text-[var(--color-text-primary)] focus:outline-none focus:border-[var(--color-accent)]"
              />
            </div>
          )}

          <button
            type="submit"
            disabled={submitting}
            className="w-full py-2 rounded bg-[var(--color-accent)] text-white font-medium hover:opacity-90 disabled:opacity-50"
          >
            {submitting ? "..." : mode === "login" ? "Sign In" : "Create Account"}
          </button>
        </form>

        <p className="mt-4 text-center text-sm text-[var(--color-text-muted)]">
          {mode === "login" ? (
            <>
              No account?{" "}
              <button onClick={() => { setMode("register"); setLocalError(null); }} className="text-[var(--color-accent)] hover:underline">
                Register
              </button>
            </>
          ) : (
            <>
              Already have an account?{" "}
              <button onClick={() => { setMode("login"); setLocalError(null); }} className="text-[var(--color-accent)] hover:underline">
                Sign in
              </button>
            </>
          )}
        </p>

        <p className="mt-6 text-center text-xs text-[var(--color-text-muted)]">
          <button
            onClick={() => onLogin("", "")}
            className="text-[var(--color-text-muted)] hover:text-[var(--color-text-primary)] underline"
          >
            Continue as guest
          </button>
        </p>
      </div>
    </div>
  );
}
