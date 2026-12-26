import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { AlertsView } from './alerts-view';
import { NotificationBell } from './notification-bell';

const api = vi.hoisted(() => ({
  getAlerts: vi.fn(),
  createAlert: vi.fn(),
  setAlertActive: vi.fn(),
  deleteAlert: vi.fn(),
  getNotifications: vi.fn(),
  markRead: vi.fn(),
}));
vi.mock('../api/alerts-api', () => api);
vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));
vi.mock('@/features/auth', () => ({ useSession: () => ({ user: { id: 'u1' }, isAuthenticated: true }) }));
vi.mock('@/features/stocks', () => ({ useStreamingSymbols: () => ({ data: ['FPT'] }) }));

const alert = {
  id: 'a1',
  symbol: 'FPT',
  kind: 'price_above',
  threshold: 47.6,
  email: false,
  active: false,
  createdAt: '2026-12-18T02:00:00Z',
  lastTriggeredAt: '2026-12-18T03:00:00Z',
};
const fired = {
  id: 'n1',
  kind: 'price_above',
  symbol: 'FPT',
  threshold: 47.6,
  value: 47.7,
  title: '',
  url: '',
  createdAt: '2026-12-18T03:00:00.123456Z',
  read: false,
};

function show() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={client}>
        <NotificationBell />
        <AlertsView initialSymbol="HPG" />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
  return client;
}

beforeEach(() => {
  vi.clearAllMocks();
  api.getAlerts.mockResolvedValue({ alerts: [alert], emailEnabled: false, max: 50 });
  api.getNotifications.mockResolvedValue({
    notifications: [fired, { ...fired, id: 'n2', kind: 'news', title: 'Bài lạ', url: 'javascript:alert(1)', read: true }],
    unread: 1,
  });
  api.markRead.mockResolvedValue(undefined);
});

describe('AlertsView', () => {
  it('sends a parsed threshold and explains a refusal', async () => {
    api.createAlert.mockRejectedValue(new ApiError(422, 'already_met', 'x'));
    show();
    expect(screen.getByLabelText('Mã cổ phiếu')).toHaveValue('HPG');
    await userEvent.click(screen.getByRole('button', { name: 'Thêm cảnh báo' }));
    expect(screen.getByRole('alert')).toHaveTextContent('Ngưỡng không hợp lệ');
    expect(api.createAlert).not.toHaveBeenCalled();

    await userEvent.type(screen.getByLabelText('Giá'), '27,5');
    await userEvent.click(screen.getByRole('button', { name: 'Thêm cảnh báo' }));
    expect(api.createAlert.mock.calls[0][0]).toEqual({
      symbol: 'HPG',
      kind: 'price_above',
      threshold: 27.5,
      email: false,
      locale: 'vi',
    });
    expect(await screen.findByText(/Giá hiện tại đã đạt ngưỡng/)).toBeInTheDocument();
  });

  it('marks an active rule with a filled dot in the good tone and a paused one with an empty dot', async () => {
    api.getAlerts.mockResolvedValue({
      alerts: [alert, { ...alert, id: 'a2', symbol: 'VNM', active: true }],
      emailEnabled: false,
      max: 50,
    });
    show();
    const on = await screen.findByText('●');
    expect(on).toHaveClass('text-tone-good');
    expect(on.parentElement).toHaveTextContent('Đang bật');
    const off = screen.getByText('○');
    expect(off).not.toHaveClass('text-tone-good');
    expect(off.parentElement).toHaveTextContent('Đã tắt');
  });

  it('turns a fired alert back on', async () => {
    api.setAlertActive.mockResolvedValue({ ...alert, active: true });
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Bật lại cảnh báo FPT' }));
    expect(api.setAlertActive.mock.calls[0][0]).toEqual({ id: 'a1', active: true });
  });

  it('shows what fired, marks it read up to the newest and never links to a script', async () => {
    show();
    expect(await screen.findByText('lên 47,70, chạm ngưỡng 47,60')).toBeInTheDocument();
    await waitFor(() => expect(api.markRead.mock.calls[0][0]).toBe(fired.createdAt));
    expect(await screen.findByRole('link', { name: 'Thông báo' })).toBeInTheDocument(); // the bell count is gone
    expect(screen.getByText(/Bài lạ/)).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Bài lạ' })).not.toBeInTheDocument();
  });

  it('asks before deleting an alert', async () => {
    api.deleteAlert.mockResolvedValue(undefined);
    show();
    await userEvent.click(await screen.findByRole('button', { name: 'Xóa cảnh báo FPT' }));
    expect(api.deleteAlert).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('button', { name: 'Xóa hẳn' }));
    expect(api.deleteAlert.mock.calls[0][0]).toBe('a1');
  });

  it('keeps the inbox on screen when a later poll fails', async () => {
    const client = show();
    await screen.findByText('lên 47,70, chạm ngưỡng 47,60');
    api.getNotifications.mockRejectedValue(new ApiError(503, 'internal_error', 'x'));
    await client.refetchQueries({ queryKey: ['notifications'] });
    expect(client.getQueryState(['notifications', 'u1'])?.status).toBe('error');
    expect(screen.getByText('lên 47,70, chạm ngưỡng 47,60')).toBeInTheDocument();
  });
});
