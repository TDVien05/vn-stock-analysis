import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { beforeEach, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/vi.json';
import { ApiError } from '@/shared/lib/http-client';
import { ScreenerView } from './screener-view';

const h = vi.hoisted(() => ({
  session: { user: { id: 'u1' } as { id: string } | null, isAuthenticated: true, status: 'authenticated' },
  getBoard: vi.fn(),
  getFilters: vi.fn(),
  saveFilter: vi.fn(),
  deleteFilter: vi.fn(),
}));
vi.mock('../api/screener-api', () => h);
vi.mock('@/features/auth', () => ({ useSession: () => h.session }));
vi.mock('@/features/stocks/api/stocks-api', () => ({ getBoard: h.getBoard, BOARD_PAGE_SIZE: 50 }));
vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} />, useRouter: () => ({ push: vi.fn() }) }));

const row = {
  symbol: 'HPG', name: 'Hòa Phát', marketId: 'STO', groupId: 'ST', indices: ['VN30'], day: '2026-12-18',
  price: 27.5, reference: 27, ceiling: null, floor: null, changePct: 1.85, volume: 1000, avgValue20: 5e11, live: false,
};

function show() {
  render(
    <NextIntlClientProvider locale="vi" messages={messages}>
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ScreenerView />
      </QueryClientProvider>
    </NextIntlClientProvider>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  h.session = { user: { id: 'u1' }, isAuthenticated: true, status: 'authenticated' };
  h.getBoard.mockResolvedValue({ items: [row], total: 120, page: 1, pageSize: 50, coverage: { withData: 900, listed: 1500 } });
  h.getFilters.mockResolvedValue({
    filters: [{ id: 'f1', name: 'Thanh khoản cao', criteria: { index: 'VN30', minValue: 2e10 }, createdAt: '' }],
    max: 20,
  });
});

it('filters, pages, goes back to page 1 for another filter, and saves what is applied', async () => {
  h.saveFilter.mockRejectedValue(new ApiError(409, 'name_taken', 'x'));
  show();
  expect(await screen.findByRole('link', { name: /HPG/ })).toHaveAttribute('href', '/stocks/HPG');
  expect(screen.getByText(/có giá 900\/1\.500 mã/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: 'Sau' }));
  expect(h.getBoard.mock.lastCall![0].page).toBe(2);

  await userEvent.type(screen.getByLabelText('Giá từ (nghìn đồng)'), 'abc');
  await userEvent.click(screen.getByRole('button', { name: 'Lọc' }));
  expect(screen.getByRole('alert')).toBeInTheDocument();

  await userEvent.clear(screen.getByLabelText('Giá từ (nghìn đồng)'));
  await userEvent.type(screen.getByLabelText('Giá từ (nghìn đồng)'), '10,5');
  await userEvent.click(screen.getByRole('button', { name: 'Lọc' }));
  expect(h.getBoard.mock.lastCall![0]).toMatchObject({ criteria: { minPrice: 10.5 }, page: 1 });

  await userEvent.type(screen.getByLabelText('Lưu tiêu chí đang dùng với tên'), 'Giá');
  await userEvent.click(screen.getByRole('button', { name: 'Lưu' }));
  expect(h.saveFilter.mock.calls[0][0]).toEqual({ name: 'Giá', criteria: { minPrice: 10.5 } });
  expect(await screen.findByText('Đã có bộ lọc tên này.')).toBeInTheDocument();
});

it('applies a saved filter to the form and the results', async () => {
  show();
  await userEvent.click(await screen.findByRole('button', { name: 'Thanh khoản cao' }));
  expect(h.getBoard.mock.lastCall![0].criteria).toEqual({ index: 'VN30', minValue: 2e10 });
  expect(screen.getByLabelText('GTGD TB 20 phiên từ (tỷ đồng)')).toHaveValue('20');
  expect(screen.getByRole('button', { name: 'VN30' })).toHaveAttribute('aria-pressed', 'true');
});

it('lets guests filter but asks them to sign in to save', async () => {
  h.session = { user: null, isAuthenticated: false, status: 'anonymous' };
  show();
  expect(await screen.findByRole('link', { name: /HPG/ })).toBeInTheDocument();
  expect(screen.getByRole('link', { name: 'Đăng nhập' })).toBeInTheDocument();
  expect(h.getFilters).not.toHaveBeenCalled();
});
