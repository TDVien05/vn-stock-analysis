import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { CompanyPanel } from './company-panel';

const api = vi.hoisted(() => ({ getCompany: vi.fn(), getStock: vi.fn() }));
vi.mock('../api/stocks-api', () => api);

function show() {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <CompanyPanel symbol="ZZZ1" />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.resetAllMocks();
  api.getStock.mockResolvedValue({ symbol: 'ZZZ1', price: { last: 50 } });
});

it('shows the profile and a market cap from shares and the live price', async () => {
  api.getCompany.mockResolvedValue({
    symbol: 'ZZZ1',
    sector: 'Sector A',
    sharesOutstanding: 2_000_000_000,
    leaders: [{ name: 'Person A', position: 'Chair' }],
    shareholders: [{ name: 'Holder B', percent: 12.5 }],
    importedAt: '2026-12-20T03:00:00Z',
  });
  show();
  expect(await screen.findByText('Sector A')).toBeInTheDocument();
  expect(screen.getByText('2.000.000.000 cp')).toBeInTheDocument();
  expect(await screen.findByText('100.000 tỷ đồng')).toBeInTheDocument(); // 2e9 * 50 * 1000 / 1e9
  expect(screen.getByText('Person A')).toBeInTheDocument();
  expect(screen.getByRole('cell', { name: '12,50%' })).toBeInTheDocument();
  expect(screen.getByText(/Cập nhật ngày/)).toBeInTheDocument();
});

it('keeps the panel with a muted line when there is no profile', async () => {
  api.getCompany.mockRejectedValue(new ApiError(404, 'not_found', ''));
  show();
  expect(await screen.findByText('Chưa có dữ liệu hồ sơ doanh nghiệp.')).toBeInTheDocument();
  expect(screen.getByRole('heading', { name: 'Hồ sơ doanh nghiệp' })).toBeInTheDocument();
});

it('says it could not load on another error', async () => {
  api.getCompany.mockRejectedValue(new ApiError(500, 'internal_error', ''));
  show();
  expect(await screen.findByText('Không tải được hồ sơ doanh nghiệp.')).toBeInTheDocument();
});
