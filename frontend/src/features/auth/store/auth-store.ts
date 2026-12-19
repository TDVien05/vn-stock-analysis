import { create } from 'zustand';
import type { AuthResponse, User } from '../types';

export type AuthStatus = 'unknown' | 'authenticated' | 'anonymous';

interface AuthState {
  /** Kept in memory only. Never written to localStorage (CLAUDE.md). */
  accessToken: string | null;
  user: User | null;
  status: AuthStatus;
  setSession: (res: AuthResponse) => void;
  setUser: (user: User) => void;
  clear: () => void;
}

export const useAuthStore = create<AuthState>((set) => ({
  accessToken: null,
  user: null,
  status: 'unknown',
  setSession: (res) => set({ accessToken: res.accessToken, user: res.user, status: 'authenticated' }),
  setUser: (user) => set({ user }),
  clear: () => set({ accessToken: null, user: null, status: 'anonymous' }),
}));
