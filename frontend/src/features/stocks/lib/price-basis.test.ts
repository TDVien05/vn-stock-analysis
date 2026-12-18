import { describe, expect, it } from 'vitest';
import { basisOf, changeOf } from './price-state';

const limits = (time: string) => ({ reference: 47.6, ceiling: 50.9, floor: 44.3, status: '', time });
const price = (time: string, last = 47.6) => ({
  last,
  quantity: 0,
  open: 0,
  high: 0,
  low: 0,
  volume: 0,
  value: 0,
  time,
});
const friday = '2026-12-11T07:45:00Z'; // 14:45 in Vietnam

describe('basisOf', () => {
  it('uses the previous close once the limits are for the next session', () => {
    for (const published of ['2026-12-11T13:49:00Z', '2026-12-14T01:00:00Z']) {
      const basis = basisOf({ limits: limits(published), price: price(friday), previousClose: 48.3 });
      expect(basis).toMatchObject({ reference: 48.3, ceiling: 0, floor: 0 });
      expect(changeOf(47.6, basis)?.pct).toBeCloseTo(-1.45, 2);
    }
  });

  it('keeps the limits during their own session, also with a trade newer than the publication', () => {
    const own = limits('2026-12-11T01:00:00Z'); // 08:00 that morning
    expect(basisOf({ limits: own, price: price(friday), previousClose: 48.3 })).toBe(own);
    const evening = limits('2026-12-11T13:49:00Z');
    const monday = price('2026-12-14T02:15:00Z');
    expect(basisOf({ limits: evening, price: monday, previousClose: 48.3 })).toBe(evening);
  });

  it('shows nothing rather than 0% when the previous close is unknown', () => {
    const rolled = limits('2026-12-11T13:49:00Z');
    expect(basisOf({ limits: rolled, price: price(friday), previousClose: null })).toBeNull();
  });
});
