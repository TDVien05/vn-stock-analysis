import { describe, expect, it } from 'vitest';
import { mergeCandle } from './merge-candle';

const DAY = 86400;
const c = (time: number, close: number) => ({ time, open: close, high: close, low: close, close, volume: 1 });
// 2026-12-10 00:00 ICT as Unix seconds (= 2026-12-09 17:00 UTC).
const d10 = Date.UTC(2026, 11, 9, 17) / 1000;

describe('mergeCandle', () => {
  it('replaces the same trading day even when stamped at another hour, keeping the stored time', () => {
    const base = [c(d10 - DAY, 1), c(d10, 2)];
    const out = mergeCandle(base, c(d10 + 9 * 3600, 3), '1D');
    expect(out).toHaveLength(2);
    expect(out[1]).toMatchObject({ time: d10, close: 3 });
    expect(base[1].close).toBe(2); // input not mutated
  });

  it('appends a newer day and ignores an older one', () => {
    const base = [c(d10, 2)];
    expect(mergeCandle(base, c(d10 + DAY, 5), '1D')).toHaveLength(2);
    expect(mergeCandle(base, c(d10 - 3 * DAY, 5), '1D')).toEqual(base);
  });

  it('matches intraday bars by exact start time', () => {
    const base = [c(1000, 1)];
    expect(mergeCandle(base, c(1000, 9), '5')[0].close).toBe(9);
    expect(mergeCandle(base, c(1300, 9), '5')).toHaveLength(2);
  });
});
