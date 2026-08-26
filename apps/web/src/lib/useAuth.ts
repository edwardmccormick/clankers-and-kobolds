import { useState, useEffect, useCallback } from "react";
import type { AuthUser } from "./api";
import { api, setAuthToken, getAuthToken } from "./api";

interface AuthState {
  user: AuthUser | null;
  loading: boolean;
  error: string | null;
}

export function useAuth() {
  const [state, setState] = useState<AuthState>({
    user: null,
    loading: !!getAuthToken(),
    error: null,
  });

  useEffect(() => {
    const token = getAuthToken();
    if (!token) return;

    api.getMe()
      .then((user) => setState({ user, loading: false, error: null }))
      .catch(() => {
        setAuthToken(null);
        setState({ user: null, loading: false, error: null });
      });
  }, []);

  const login = useCallback(async (email: string, password: string) => {
    setState((s) => ({ ...s, error: null, loading: true }));
    try {
      const resp = await api.login(email, password);
      setAuthToken(resp.token);
      setState({ user: resp.user, loading: false, error: null });
    } catch (e) {
      setState({ user: null, loading: false, error: (e as Error).message });
      throw e;
    }
  }, []);

  const register = useCallback(async (email: string, displayName: string, password: string) => {
    setState((s) => ({ ...s, error: null, loading: true }));
    try {
      const resp = await api.register(email, displayName, password);
      setAuthToken(resp.token);
      setState({ user: resp.user, loading: false, error: null });
    } catch (e) {
      setState({ user: null, loading: false, error: (e as Error).message });
      throw e;
    }
  }, []);

  const logout = useCallback(async () => {
    try {
      await api.logout();
    } catch {
      // ignore
    }
    setAuthToken(null);
    setState({ user: null, loading: false, error: null });
  }, []);

  return {
    user: state.user,
    loading: state.loading,
    error: state.error,
    login,
    register,
    logout,
  };
}
