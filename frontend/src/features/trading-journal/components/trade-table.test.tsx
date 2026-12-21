import { fireEvent, render, screen } from '@testing-library/react';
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
  expect(screen.getByRole('button', { name: en.journal.table.confirmDelete })).toHaveFocus();
  fireEvent.click(screen.getByRole('button', { name: en.journal.form.cancel }));
  expect(screen.getByRole('button', { name: en.journal.table.delete })).toHaveFocus();
  expect(onDelete).not.toHaveBeenCalled();
});
