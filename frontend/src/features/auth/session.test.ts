import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '@/shared/lib/http-client';
import * as authApi from './api/auth-api';
import { refreshSession } from './session';
import { useAuthStore } from './store/auth-store';

vi.mock('./api/auth-api', () => ({ refresh: vi.fn() }));
const refresh = vi.mocked(authApi.refresh);

const user = { id: 'u1', email: 'vien@example.com', fullName: 'Doan Vien', role: 'user' as const, hasPassword: true };
const session = { accessToken: 'at2', tokenType: 'Bearer' as const, expiresAt: '2026-12-31T00:00:00Z', user };

beforeEach(() => {
  vi.clearAllMocks();
  useAuthStore.setState({ accessToken: null, user: null, status: 'unknown', offline: false });
});

describe('refreshSession', () => {
  it('signs the user out when the API rejects the session with 401', async () => {
    useAuthStore.setState({ accessToken: 'at', user, status: 'authenticated' });
    refresh.mockRejectedValue(new ApiError(401, 'unauthorized', 'x'));
    await expect(refreshSession()).resolves.toBeNull();
    expect(useAuthStore.getState()).toMatchObject({ status: 'anonymous', accessToken: null, user: null });
  });

  it.each([0, 503, 429])('keeps the first load unknown and offline when the API answers %i', async (status) => {
    refresh.mockRejectedValue(new ApiError(status, 'x', 'x'));
    await refreshSession();
    expect(useAuthStore.getState()).toMatchObject({ status: 'unknown', offline: true });
  });

  it('keeps an authenticated user when the API is temporarily down', async () => {
    useAuthStore.setState({ accessToken: 'at', user, status: 'authenticated' });
    refresh.mockRejectedValue(new ApiError(503, 'x', 'x'));
    await refreshSession();
    expect(useAuthStore.getState()).toMatchObject({ status: 'authenticated', user, offline: false });
  });

  it('clears the offline flag once the session is restored', async () => {
    useAuthStore.setState({ offline: true });
    refresh.mockResolvedValue(session);
    await expect(refreshSession()).resolves.toBe('at2');
    expect(useAuthStore.getState()).toMatchObject({ status: 'authenticated', user, offline: false });
  });
});
