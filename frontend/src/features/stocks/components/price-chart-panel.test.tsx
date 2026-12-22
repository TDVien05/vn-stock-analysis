import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import type { ReactNode } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { EventsPanel } from './events-panel';
import { PriceChartPanel } from './price-chart-panel';

const api = vi.hoisted(() => ({ getStockSeries: vi.fn(), getStockEvents: vi.fn() }));
vi.mock('../api/stocks-api', () => api);

function show(node: ReactNode) {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        {node}
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

const bar = (year: number, close: number) => ({
  time: Date.UTC(year, 0, 4, 2) / 1000,
  open: close,
  high: close,
  low: close,
  close,
  volume: 1,
});

beforeEach(() => {
  vi.resetAllMocks();
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      disconnect() {}
    },
  );
  api.getStockSeries.mockImplementation((_s: string, res: string) =>
    res === '1M'
      ? Promise.reject(new ApiError(404, 'no_data', ''))
      : Promise.resolve({ candles: [bar(2024, 50), bar(2025, 75), bar(2026, 100)] }),
  );
});

it('shows every year bar, with the change since the first one and no range tabs', async () => {
  show(<PriceChartPanel symbol="FPT" />);
  expect(await screen.findByText(/trong 6M/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: 'Năm' }));
  expect(await screen.findByText(/từ 2024/)).toBeInTheDocument();
  expect(screen.getByText(/100,00%/)).toBeInTheDocument(); // 50 -> 100
  expect(screen.queryByLabelText('Khoảng thời gian biểu đồ')).not.toBeInTheDocument();
});

it('says that the long history is still being loaded', async () => {
  show(<PriceChartPanel symbol="FPT" />);
  await userEvent.click(screen.getByRole('button', { name: 'Tháng' }));
  expect(await screen.findByText(/Đang lấy lịch sử nhiều năm/)).toBeInTheDocument();
});

it('lists upcoming events, with a dash for a date that is not known', async () => {
  api.getStockEvents.mockResolvedValue({
    symbol: 'FPT',
    fetchedAt: '',
    events: [{ name: 'Cổ tức', exDate: '2026-12-25', recordDate: '2026-12-28', processDate: null, description: '1.000đ' }],
  });
  show(<EventsPanel symbol="FPT" />);
  expect(await screen.findByText('Cổ tức')).toBeInTheDocument();
  expect(screen.getByText('25 thg 12, 2026')).toBeInTheDocument();
  expect(screen.getByText('—')).toBeInTheDocument();
});
