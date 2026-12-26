import { act, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import * as authApi from '../api/auth-api';
import { useAuthStore } from '../store/auth-store';
import { AuthBootstrap } from './auth-bootstrap';

const pathname = vi.hoisted(() => ({ current: '/stocks' }));
vi.mock('@/i18n/navigation', () => ({ usePathname: () => pathname.current }));
vi.mock('../api/auth-api', () => ({ refresh: vi.fn() }));
const refresh = vi.mocked(authApi.refresh);

const notice = () => screen.queryByRole('status');
const user = { id: 'u1', email: 'vien@example.com', fullName: 'Doan Vien', role: 'user' as const, hasPassword: true };
const session = { accessToken: 'at', tokenType: 'Bearer' as const, expiresAt: '2026-12-31T00:00:00Z', user };

function renderBootstrap() {
  return render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <AuthBootstrap />
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  pathname.current = '/stocks';
  useAuthStore.setState({ accessToken: null, user: null, status: 'unknown', offline: false });
  refresh.mockRejectedValue(new ApiError(503, 'x', 'x'));
});

afterEach(() => {
  vi.useRealTimers();
});

describe('AuthBootstrap', () => {
  it('shows a status notice while the API cannot be reached', async () => {
    renderBootstrap();
    expect(await screen.findByRole('status')).toHaveTextContent(messages.auth.offline.message);
  });

  it('shows no notice on the landing page', async () => {
    pathname.current = '/';
    renderBootstrap();
    await act(async () => {});
    expect(useAuthStore.getState().offline).toBe(true);
    expect(notice()).not.toBeInTheDocument();
  });

  it('retries after 5 seconds and hides the notice once the API answers', async () => {
    vi.useFakeTimers();
    renderBootstrap();
    await act(async () => {});
    expect(refresh).toHaveBeenCalledTimes(1);
    expect(notice()).toBeInTheDocument();

    refresh.mockResolvedValueOnce(session);
    await act(async () => {
      await vi.advanceTimersByTimeAsync(5_000);
    });
    expect(refresh).toHaveBeenCalledTimes(2);
    expect(notice()).not.toBeInTheDocument();
    expect(useAuthStore.getState().status).toBe('authenticated');
  });

  it('retries at once when the browser comes back online', async () => {
    renderBootstrap();
    await act(async () => {});
    expect(refresh).toHaveBeenCalledTimes(1);

    await act(async () => {
      window.dispatchEvent(new Event('online'));
    });
    expect(refresh).toHaveBeenCalledTimes(2);
  });
});
