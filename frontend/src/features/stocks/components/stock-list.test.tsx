import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { ApiError } from '@/shared/lib/http-client';
import { StockList } from './stock-list';

const list = vi.hoisted(() => ({ current: {} as object }));
vi.mock('../hooks/use-stocks', () => ({ useStockList: () => list.current }));
vi.mock('../hooks/use-stock-list-stream', () => ({ useStockListStream: () => 'live' }));
vi.mock('./catalog-search', () => ({ CatalogSearch: () => null }));
vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));

it('shows dashes, not zeros, in the summary tiles when the list fails to load', () => {
  list.current = { data: undefined, error: new ApiError(503, 'x', 'x'), errorUpdatedAt: 1, isFetching: false, refetch: vi.fn() };
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <StockList />
    </NextIntlClientProvider>,
  );
  const values = Array.from(document.querySelectorAll('dd'), (d) => d.textContent);
  expect(values).toEqual(['—', '—', '—', '—']);
  expect(screen.getByRole('alert')).toHaveTextContent(en.common.loadError.message);
});
