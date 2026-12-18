'use client';

import { useAuthStore } from '../store/auth-store';

export function useSession() {
  const user = useAuthStore((s) => s.user);
  const status = useAuthStore((s) => s.status);
  return { user, status, isAuthenticated: status === 'authenticated' };
}
