import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { MarketPanel } from './market-panel';

const snapshot = {
  name: 'VNINDEX',
  value: 1285.4,
  priorValue: 1280,
  change: 5.4,
  changePercent: 0.42,
  high: 1290.1,
  low: 1270.3,
  totalVolume: 800000000,
  totalValue: 14559.008,
  advancers: 210,
  decliners: 180,
  unchanged: 40,
  ceilingCount: 3,
  floorCount: 1,
  time: '',
  fetchedAt: '2026-12-22T03:00:00Z',
};
const market = vi.hoisted(() => ({ snap: undefined as unknown }));

vi.mock('@/features/dashboard', () => ({
  useIndexSnapshot: () => ({ data: market.snap }),
  useIndexSeries: () => ({ data: undefined }),
  useMarketStatus: () => ({ data: undefined }),
}));

describe('MarketPanel', () => {
  it('shows the traded value in billions of VND, grouped by locale', () => {
    market.snap = snapshot;
    const { container } = render(
      <NextIntlClientProvider locale="vi" messages={messages}>
        <MarketPanel />
      </NextIntlClientProvider>,
    );
    const label = screen.getByText('GT khớp (tỷ đồng)');
    expect(label.nextElementSibling).toHaveTextContent('14.559');
    expect(container).not.toHaveTextContent('nghìn');
  });
});
