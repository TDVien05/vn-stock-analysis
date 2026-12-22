import { create } from 'zustand';
import type { AuthResponse, User } from '../types';

export type AuthStatus = 'unknown' | 'authenticated' | 'anonymous';

interface AuthState {
  /** Kept in memory only. Never written to localStorage (CLAUDE.md). */
  accessToken: string | null;
  user: User | null;
  status: AuthStatus;
  /** True while the first session check cannot reach the API (network error, 408, 429, 5xx). */
  offline: boolean;
  setSession: (res: AuthResponse) => void;
  setUser: (user: User) => void;
  setOffline: (offline: boolean) => void;
  clear: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  status: 'unknown',
  offline: false,
  setSession: (res) =>
    set({ accessToken: res.accessToken, user: res.user, status: 'authenticated', offline: false }),
  setUser: (user) => set({ user }),
  setOffline: (offline) => set({ offline }),
  clear: () => set({ accessToken: null, user: null, status: 'anonymous', offline: false }),
}));
