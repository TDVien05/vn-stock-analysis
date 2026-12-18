import { registerAuthBridge } from '@/shared/lib/http-client';
import * as authApi from './api/auth-api';
import { useAuthStore } from './store/auth-store';

let inflight: Promise<string | null> | null = null;

/**
 * Refreshes the session using the refresh cookie. Concurrent callers share one request,
 * because the backend rotates the refresh token (the old one works only a few seconds longer).
 */
export function refreshSession(): Promise<string | null> {
  inflight ??= authApi
    .refresh()
    .then((res) => {
      useAuthStore.getState().setSession(res);
      return res.accessToken;
    })
    .catch(() => {
      useAuthStore.getState().clear();
      return null;
    })
    .finally(() => {
      inflight = null;
    });
  return inflight;
}

/** Connects the shared http client to this feature. Safe to call more than once. */
export function installAuthBridge(): void {
  registerAuthBridge({
    getAccessToken: () => useAuthStore.getState().accessToken,
    refresh: refreshSession,
  });
}
