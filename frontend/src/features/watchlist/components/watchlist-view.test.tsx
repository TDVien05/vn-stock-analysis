import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { ApiError } from '@/shared/lib/http-client';
import { getWatchlists } from '../api/watchlist-api';
import { WatchlistView } from './watchlist-view';

vi.mock('../api/watchlist-api', () => ({
  getWatchlists: vi.fn(),
  createWatchlist: vi.fn(),
  renameWatchlist: vi.fn(),
  deleteWatchlist: vi.fn(),
  addSymbol: vi.fn(),
  removeSymbol: vi.fn(),
}));
vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));
vi.mock('@/features/auth', () => ({ useSession: () => ({ isAuthenticated: true, user: { id: 'u1' } }) }));
vi.mock('@/features/stocks', () => ({ useStocksStream: () => undefined, useStreamingSymbols: () => ({ data: [] }) }));

function renderView() {
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <WatchlistView />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe('WatchlistView', () => {
  it('shows the load error, not the "no lists" text, when the lists cannot be loaded', async () => {
    vi.mocked(getWatchlists).mockRejectedValue(new ApiError(500, 'internal_error', 'x'));
    renderView();
    expect(await screen.findByRole('alert')).toHaveTextContent(en.common.loadError.message);
    expect(screen.queryByText(en.watchlist.noLists)).not.toBeInTheDocument();
  });

  it('says there is no list when the account has none', async () => {
    vi.mocked(getWatchlists).mockResolvedValue([]);
    renderView();
    expect(await screen.findByText(en.watchlist.noLists)).toBeInTheDocument();
  });
});
