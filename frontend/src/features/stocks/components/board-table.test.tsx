import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { NextIntlClientProvider } from 'next-intl';
import { expect, it, vi } from 'vitest';
import messages from '@/i18n/messages/en.json';
import type { BoardRow } from '../types';
import { BoardTable } from './board-table';

vi.mock('@/i18n/navigation', () => ({ Link: (p: object) => <a {...p} /> }));

const row: BoardRow = {
  symbol: 'AAA',
  name: '',
  marketId: 'STO',
  groupId: 'ST',
  indices: [],
  day: '',
  price: 10,
  reference: 10,
  ceiling: 10.7,
  floor: null,
  changePct: 0,
  volume: 5,
  avgValue20: null,
  sector: null,
  marketCap: null,
  live: true,
};
const ui = (price: number | null, onSort = vi.fn()) => (
  <NextIntlClientProvider locale="en" messages={messages}>
    <BoardTable
      rows={[{ ...row, price }]}
      sort={{ key: 'price', desc: true }}
      onSort={onSort}
      label="Board"
    />
  </NextIntlClientProvider>
);

it('flashes only when the price moves, in the direction of the move', () => {
  const { container, rerender } = render(ui(10));
  expect(container.querySelector('.flash-up, .flash-down')).toBeNull();
  rerender(ui(10.7));
  expect(container.querySelector('.flash-up')).toHaveTextContent('▲10.70');
  expect(container.querySelector('.flash-up')).toHaveClass('text-price-ceil');
  rerender(ui(9.9));
  expect(container.querySelector('.flash-down')).toHaveTextContent('▼9.90');
});

it('shows unknown as a dash and reports the sorted column', async () => {
  const onSort = vi.fn();
  render(ui(null, onSort));
  expect(screen.getAllByText('—').length).toBeGreaterThan(1);
  expect(screen.getByRole('columnheader', { name: /Price/ })).toHaveAttribute('aria-sort', 'descending');
  await userEvent.click(screen.getByRole('button', { name: /Price/ }));
  expect(onSort).toHaveBeenCalledWith({ key: 'price', desc: false });
});
