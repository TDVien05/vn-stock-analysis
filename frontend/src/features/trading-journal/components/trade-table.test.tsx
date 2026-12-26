import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { tradeSchema } from '../types';
import { TradeTable } from './trade-table';

vi.mock('@/i18n/navigation', () => ({ Link: 'a' }));

it('keeps keyboard focus when a delete is asked for and cancelled', () => {
  const trade = tradeSchema.parse({
    id: 't1', symbol: 'FPT', side: 'buy', date: '2026-12-01', price: 1000, quantity: 100, fee: 0, tax: 0,
    reason: '', takeProfit: null, stopLoss: null, emotion: '', tags: [], review: '', images: [],
  });
  const onDelete = vi.fn();
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <TradeTable trades={[trade]} onEdit={() => {}} onDelete={onDelete} />
    </NextIntlClientProvider>,
  );
  fireEvent.click(screen.getByRole('button', { name: en.journal.table.delete }));
  expect(screen.getByRole('button', { name: en.common.confirmDelete.confirm })).toHaveFocus();
  fireEvent.click(screen.getByRole('button', { name: en.common.confirmDelete.cancel }));
  expect(screen.getByRole('button', { name: en.journal.table.delete })).toHaveFocus();
  expect(onDelete).not.toHaveBeenCalled();
});

it('shows buy and sell in the side tones, not the price colours', () => {
  const base = { date: '2026-12-01', price: 1000, quantity: 100, fee: 0, tax: 0, reason: '', takeProfit: null, stopLoss: null, emotion: '', tags: [], review: '', images: [] };
  const trades = [
    tradeSchema.parse({ ...base, id: 't1', symbol: 'FPT', side: 'buy' }),
    tradeSchema.parse({ ...base, id: 't2', symbol: 'HPG', side: 'sell' }),
  ];
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <TradeTable trades={trades} onEdit={() => {}} onDelete={() => {}} />
    </NextIntlClientProvider>,
  );
  expect(screen.getByText('Buy')).toHaveClass('text-tone-good');
  expect(screen.getByText('Sell')).toHaveClass('text-tone-bad');
  expect(screen.getByText('Buy').className).not.toMatch(/price-/);
  expect(screen.getByText('Sell').className).not.toMatch(/price-/);
});

it('moves the focus to the next row edit button after a confirmed delete', async () => {
  const base = { side: 'buy', date: '2026-12-01', price: 1000, quantity: 100, fee: 0, tax: 0, reason: '', takeProfit: null, stopLoss: null, emotion: '', tags: [], review: '', images: [] };
  const trades = [
    tradeSchema.parse({ ...base, id: 't1', symbol: 'FPT' }),
    tradeSchema.parse({ ...base, id: 't2', symbol: 'HPG' }),
  ];
  const onDelete = vi.fn().mockResolvedValue(undefined);
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <TradeTable trades={trades} onEdit={() => {}} onDelete={onDelete} />
    </NextIntlClientProvider>,
  );
  fireEvent.click(screen.getAllByRole('button', { name: en.journal.table.delete })[0]);
  fireEvent.click(screen.getByRole('button', { name: en.common.confirmDelete.confirm }));
  await waitFor(() => expect(onDelete).toHaveBeenCalledWith('t1'));
  await waitFor(() => expect(screen.getAllByRole('button', { name: en.journal.table.edit })[1]).toHaveFocus());
});
