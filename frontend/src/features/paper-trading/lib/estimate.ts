import type { Account } from '../types';

/** What an order would cost or bring in at `price`; the server computes the real figures at fill time. */
export function estimate(rules: Account['rules'], side: 'buy' | 'sell', price: number, quantity: number) {
  const value = price * quantity;
  const fee = Math.round((value * rules.feeBps) / 10_000);
  const tax = side === 'sell' ? Math.round((value * rules.taxBps) / 10_000) : 0;
  return { fee, tax, total: side === 'buy' ? value + fee : value - fee - tax };
}

/** The largest whole-lot buy the cash covers, fee included. */
export function maxBuy(rules: Account['rules'], cash: number, price: number): number {
  if (price <= 0) return 0;
  let lots = Math.floor(cash / (price * rules.lot));
  while (lots > 0 && estimate(rules, 'buy', price, lots * rules.lot).total > cash) lots--;
  return lots * rules.lot;
}
