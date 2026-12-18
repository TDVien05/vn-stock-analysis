import { describe, expect, it } from 'vitest';
import { estimate, maxBuy } from './estimate';

const rules = { lot: 100, feeBps: 15, taxBps: 10 };

describe('paper order estimate', () => {
  it('adds the fee to a buy and takes fee and tax from a sell', () => {
    expect(estimate(rules, 'buy', 50_000, 1000)).toEqual({ fee: 75_000, tax: 0, total: 50_075_000 });
    expect(estimate(rules, 'sell', 50_000, 1000)).toEqual({ fee: 75_000, tax: 50_000, total: 49_875_000 });
  });

  it('keeps the largest buy inside the cash, fee included', () => {
    expect(maxBuy(rules, 100_000_000, 50_000)).toBe(1900);
    expect(maxBuy(rules, 1_000_000, 47_600)).toBe(0);
  });
});
