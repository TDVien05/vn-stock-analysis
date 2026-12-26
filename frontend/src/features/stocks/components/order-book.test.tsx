import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it } from 'vitest';
import { OrderBook } from './order-book';

const messages = {
  stocks: { book: { bid: 'Bid', offer: 'Offer', totalBid: 'Total bid', totalOffer: 'Total offer' } },
};
const limits = { reference: 26, ceiling: 27.8, floor: 24.2, status: 'NO_HALT', time: '' };
const quote = {
  bids: [
    { price: 26.75, quantity: 1000 },
    { price: 26.7, quantity: 500 },
  ],
  offers: [{ price: 26.8, quantity: 200 }],
  totalBid: 8000,
  totalOffer: 9000,
  time: '',
};

describe('OrderBook', () => {
  it('lists every level with locale-formatted price and quantity', () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <OrderBook quote={quote} limits={limits} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByText('26.75')).toBeInTheDocument();
    expect(screen.getByText('1,000')).toBeInTheDocument();
    expect(screen.getByText('26.80')).toBeInTheDocument();
    expect(screen.getByText(/Total bid\s+8,000/)).toBeInTheDocument();
  });

  it('puts price and quantity in separate cells of each row, under both side titles', () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <OrderBook quote={quote} limits={limits} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByText('Bid')).toBeInTheDocument();
    expect(screen.getByText('Offer')).toBeInTheDocument();
    const price = screen.getByText('26.80');
    const qty = screen.getByText('200');
    expect(price).not.toBe(qty);
    expect(price.parentElement).toBe(qty.parentElement);
  });

  it('colours prices by their state against the reference price', () => {
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <OrderBook quote={quote} limits={limits} />
      </NextIntlClientProvider>,
    );
    expect(screen.getByText('26.75')).toHaveClass('text-price-up');
  });
});
