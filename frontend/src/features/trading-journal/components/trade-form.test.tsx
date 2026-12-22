import { fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it, vi } from 'vitest';
import en from '@/i18n/messages/en.json';
import { parseWhole } from '../lib/money';
import { TradeForm } from './trade-form';

function setup() {
  const onSubmit = vi.fn();
  render(
    <NextIntlClientProvider locale="en" messages={en}>
      <TradeForm symbols={[]} pending={false} error={null} onSubmit={onSubmit} onCancel={() => {}} />
    </NextIntlClientProvider>,
  );
  const type = (label: string, value: string) =>
    fireEvent.change(screen.getByLabelText(label), { target: { value } });
  const save = () => fireEvent.click(screen.getByRole('button', { name: en.journal.form.save }));
  return { onSubmit, type, save };
}
const f = en.journal.form;

describe('TradeForm', () => {
  it('fills fee and sell tax from the order value until the user changes them', () => {
    const { onSubmit, type, save } = setup();
    fireEvent.click(screen.getByRole('button', { name: en.journal.side.sell }));
    type(f.symbol, 'hpg');
    type(f.price, '20.000');
    type(f.quantity, '1,000');
    expect(screen.getByLabelText(f.fee)).toHaveValue('30000');
    expect(screen.getByLabelText(f.tax)).toHaveValue('20000');
    type(f.fee, '1000');
    type(f.quantity, '500');
    expect(screen.getByLabelText(f.fee)).toHaveValue('1000');
    expect(screen.getByLabelText(f.tax)).toHaveValue('10000');
    save();
    expect(onSubmit).toHaveBeenCalledWith(
      expect.objectContaining({ symbol: 'HPG', side: 'sell', price: 20000, quantity: 500, fee: 1000, tax: 10000, stopLoss: null }),
    );
  });

  it('refuses a price typed in thousands, as the board shows it', () => {
    const { onSubmit, type, save } = setup();
    type(f.symbol, 'FPT');
    type(f.price, '47.6');
    type(f.quantity, '100');
    save();
    expect(onSubmit).not.toHaveBeenCalled();
    const price = screen.getByLabelText(f.price);
    expect(price).toBeInvalid();
    expect(price).toHaveAccessibleDescription(f.invalid.price);
    expect(price).toHaveFocus();
  });

  it('marks each empty required field with its own message and focuses the symbol', () => {
    const { onSubmit, save } = setup();
    save();
    expect(onSubmit).not.toHaveBeenCalled();
    const symbol = screen.getByLabelText(f.symbol);
    expect(symbol).toBeInvalid();
    expect(symbol).toHaveAccessibleDescription(f.invalid.symbol);
    expect(screen.getByLabelText(f.price)).toHaveAccessibleDescription(f.invalid.price);
    expect(screen.getByLabelText(f.quantity)).toHaveAccessibleDescription(f.invalid.quantity);
    expect(symbol).toHaveFocus();
  });

  it('clears only the error of the field being edited', () => {
    const { type, save } = setup();
    save();
    type(f.symbol, 'FPT');
    expect(screen.getByLabelText(f.symbol)).not.toBeInvalid();
    expect(screen.getByLabelText(f.price)).toBeInvalid();
  });

  it('refuses a price of 47 dong', () => {
    const { onSubmit, type, save } = setup();
    type(f.symbol, 'FPT');
    type(f.price, '47');
    type(f.quantity, '100');
    save();
    expect(onSubmit).not.toHaveBeenCalled();
    expect(screen.getByLabelText(f.price)).toBeInvalid();
  });

  it('refuses a sell at 0 but accepts a buy at 0 (a free stock dividend)', () => {
    const { onSubmit, type, save } = setup();
    fireEvent.click(screen.getByRole('button', { name: en.journal.side.sell }));
    type(f.symbol, 'HPG');
    type(f.price, '0');
    type(f.quantity, '100');
    save();
    expect(onSubmit).not.toHaveBeenCalled();
    expect(screen.getByLabelText(f.price)).toBeInvalid();

    fireEvent.click(screen.getByRole('button', { name: en.journal.side.buy }));
    save();
    expect(onSubmit).toHaveBeenCalledWith(expect.objectContaining({ side: 'buy', price: 0, quantity: 100 }));
  });
});

describe('parseWhole', () => {
  it('reads grouped digits and refuses decimals', () => {
    expect(['47600', '47.600', '47,600', '1.000.000'].map(parseWhole)).toEqual([47600, 47600, 47600, 1000000]);
    expect(['47.6', '47,65', '', '-1', '1.00'].map(parseWhole)).toEqual([null, null, null, null, null]);
  });
});
