import { render, screen, within } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/en.json';
import type { Stock } from '../types';
import { StockView } from './stock-view';

const stock = vi.hoisted(() => ({ current: null as unknown }));
vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));
vi.mock('../hooks/use-stock-stream', () => ({ useStockStream: () => 'live' }));
vi.mock('../hooks/use-stocks', () => ({ useStock: () => ({ data: stock.current }) }));
vi.mock('./price-chart-panel', () => ({ PriceChartPanel: () => null }));

const base: Stock = {
  symbol: 'AAA',
  instrument: null,
  limits: { reference: 47.6, ceiling: 50.9, floor: 44.3, status: '', time: '2026-12-11T13:49:00Z' }, // 20:49 in Vietnam
  price: { last: 47.6, quantity: 0, open: 48, high: 48.5, low: 47.5, volume: 10, value: 1, time: '2026-12-11T07:45:00Z' },
  quote: null,
  trades: [],
  foreign: null,
  previousClose: 48.3,
  pending: false,
};

function cell(scope: HTMLElement, term: string) {
  return within(scope).getByText(term).closest('div')?.querySelector('dd')?.textContent;
}
function show(s: Stock) {
  stock.current = s;
  return render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <StockView symbol="AAA" />
    </NextIntlClientProvider>,
  );
}

describe('StockView price limits', () => {
  it('after the close, shows the reference the change is measured against and the next limits apart', () => {
    show(base);
    const next = screen.getByRole('region', { name: 'Limits for the next session' });
    expect(cell(next, 'Reference')).toBe('47.60');
    expect(cell(next, 'Ceiling')).toBe('50.90');
    next.remove();
    expect(screen.getByText('-0.70')).toBeInTheDocument();
    expect(cell(document.body, 'Reference')).toBe('48.30');
    expect(cell(document.body, 'Ceiling')).toBe('—');
  });

  it('during the session, shows that session only', () => {
    show({ ...base, limits: { ...base.limits!, time: '2026-12-11T01:00:00Z' } });
    expect(screen.queryByText('Limits for the next session')).not.toBeInTheDocument();
    expect(cell(document.body, 'Reference')).toBe('47.60');
  });
});
