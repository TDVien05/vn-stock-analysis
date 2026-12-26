import { render, screen, within } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import type { ComponentProps } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { DashboardView } from './dashboard-view';

const state = vi.hoisted(() => ({
  authenticated: true,
  lists: {} as Record<string, unknown>,
  tracked: {} as Record<string, unknown>,
}));

vi.mock('@/features/auth', () => ({
  useSession: () =>
    state.authenticated
      ? { status: 'authenticated', isAuthenticated: true, user: { role: 'user' } }
      : { status: 'anonymous', isAuthenticated: false, user: null },
}));
vi.mock('@/features/stocks', () => ({ useStreamingSymbols: () => state.tracked }));
vi.mock('@/features/watchlist', () => ({ useWatchlists: () => state.lists }));
vi.mock('@/i18n/navigation', () => ({
  usePathname: () => '/',
  Link: (p: ComponentProps<'a'>) => <a {...p} />,
}));
vi.mock('../hooks/use-market', () => ({
  useIndexSnapshot: () => ({ data: undefined, isLoading: false, error: null }),
  useIndexSeries: () => ({ data: undefined, isLoading: false, error: null }),
  useMarketStatus: () => ({ data: undefined }),
}));
vi.mock('../hooks/use-market-stream', () => ({ useMarketStream: () => 'offline' }));

const view = () =>
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <DashboardView />
    </NextIntlClientProvider>,
  );

/** The watchlist card: the panel whose heading is the given title. */
const panel = (title: string) => screen.getByRole('heading', { name: title }).closest('section')!;

beforeEach(() => {
  state.authenticated = true;
  state.lists = {
    data: [
      { id: 1, symbols: [{ symbol: 'VCB' }, { symbol: 'FPT' }] },
      { id: 2, symbols: [{ symbol: 'FPT' }, { symbol: 'HPG' }] },
    ],
    isLoading: false,
    isError: false,
  };
  state.tracked = { data: ['MWG'], isLoading: false, isError: false };
});

describe('DashboardView watchlist panel', () => {
  it('shows the union of the signed-in user lists, each symbol once', () => {
    view();
    const card = panel('Danh sách theo dõi');
    const links = within(card)
      .getAllByRole('link')
      .filter((a) => a.getAttribute('href')?.startsWith('/stocks/'))
      .map((a) => a.textContent);
    expect(links).toEqual(['VCB', 'FPT', 'HPG']);
  });

  it('does not show the streaming symbols to a signed-in user', () => {
    view();
    expect(screen.queryByText('MWG')).not.toBeInTheDocument();
  });

  it('shows the streaming symbols to a guest under the live-symbols heading', () => {
    state.authenticated = false;
    state.lists = { data: undefined, isLoading: false, isError: false };
    view();
    expect(screen.queryByRole('heading', { name: 'Danh sách theo dõi' })).not.toBeInTheDocument();
    const card = panel('Mã đang có giá realtime');
    expect(within(card).getByRole('link', { name: 'MWG' })).toBeInTheDocument();
  });

  it('shows the load error, not the empty hint, when the signed-in lists fail', () => {
    state.lists = { data: undefined, isLoading: false, isError: true };
    view();
    const card = panel('Danh sách theo dõi');
    expect(within(card).getByRole('alert')).toHaveTextContent('Không tải được dữ liệu.');
    expect(within(card).getByRole('button', { name: 'Thử lại' })).toBeInTheDocument();
    expect(within(card).queryByText('Bạn chưa theo dõi mã nào. Bấm Xem tất cả để thêm mã.')).not.toBeInTheDocument();
  });
});
