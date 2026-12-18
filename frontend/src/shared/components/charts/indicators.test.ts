import { describe, expect, it } from 'vitest';
import { bollinger, ema, macd, rsi, sma, trendAt, trendlines } from './indicators';

describe('indicators', () => {
  it('sma averages the window and is null during warm-up', () => {
    expect(sma([1, 2, 3, 4, 5], 3)).toEqual([null, null, 2, 3, 4]);
  });

  it('ema seeds with the simple average then smooths', () => {
    const e = ema([1, 2, 3, 4, 5], 3);
    expect(e.slice(0, 2)).toEqual([null, null]);
    expect(e[2]).toBeCloseTo(2);
    expect(e[3]).toBeCloseTo(3);
    expect(e[4]).toBeCloseTo(4);
    expect(ema([1, 2], 3)).toEqual([null, null]);
  });

  it('bollinger bands collapse on a flat series and widen with volatility', () => {
    const flat = bollinger([5, 5, 5, 5, 5], 3);
    expect(flat.upper[4]).toBe(5);
    expect(flat.lower[4]).toBe(5);
    const b = bollinger([1, 2, 3], 3, 2); // mean 2, population sd sqrt(2/3)
    expect(b.mid[2]).toBe(2);
    expect(b.upper[2]).toBeCloseTo(2 + 2 * Math.sqrt(2 / 3));
    expect(b.lower[2]).toBeCloseTo(2 - 2 * Math.sqrt(2 / 3));
  });

  it('rsi is 100 on a steady rise, 0 on a steady fall, 50 when flat', () => {
    const up = Array.from({ length: 20 }, (_, i) => i + 1);
    expect(rsi(up, 14)[19]).toBe(100);
    expect(rsi([...up].reverse(), 14)[19]).toBe(0);
    expect(rsi(new Array(20).fill(3), 14)[19]).toBe(50);
    expect(
      rsi(up, 14)
        .slice(0, 14)
        .every((v) => v === null),
    ).toBe(true);
  });

  it('rsi stays inside 0-100 on noisy data', () => {
    const noisy = Array.from({ length: 60 }, (_, i) => 100 + Math.sin(i / 3) * 10 + (i % 7));
    for (const v of rsi(noisy, 14)) {
      if (v === null) continue;
      expect(v).toBeGreaterThanOrEqual(0);
      expect(v).toBeLessThanOrEqual(100);
    }
  });

  it('macd is zero on a flat series and positive on an uptrend', () => {
    const flat = macd(new Array(60).fill(10));
    expect(flat.macd[59]).toBeCloseTo(0);
    expect(flat.hist[59]).toBeCloseTo(0);
    const up = macd(Array.from({ length: 80 }, (_, i) => 10 + i));
    expect(up.macd[79]).toBeGreaterThan(0);
    expect(up.macd.slice(0, 25).every((v) => v === null)).toBe(true); // slow EMA needs 26 bars
    expect(up.signal[32]).toBeNull(); // signal needs 9 MACD values: first at index 33
    expect(up.signal[33]).not.toBeNull();
  });
});

describe('trendlines', () => {
  const bar = (v: number) => ({ high: v + 0.2, low: v - 0.2 });
  // Zig-zag between a floor and a ceiling that move together: floor f(k), ceiling f(k) + 10.
  const channel = (slope: number) =>
    Array.from({ length: 40 }, (_, i) => {
      const base = 50 + slope * i;
      const phase = [0, 5, 10, 5][i % 4];
      return bar(base + phase);
    });
  const get = (ls: ReturnType<typeof trendlines>, k: string) => ls.find((l) => l.kind === k);
  it('draws a rising support and resistance in an uptrend', () => {
    const ls = trendlines(channel(0.5));
    expect(get(ls, 'support')!.p2).toBeGreaterThan(get(ls, 'support')!.p1);
    expect(get(ls, 'resistance')!.p2).toBeGreaterThan(get(ls, 'resistance')!.p1);
  });
  it('still draws a support line in a downtrend (descending, under the lows)', () => {
    const s = get(trendlines(channel(-0.5)), 'support')!;
    expect(s.p2).toBeLessThan(s.p1);
    expect(trendAt(s, 39)).toBeLessThanOrEqual(channel(-0.5)[39].low + 0.1);
  });
  it('never cuts through a candle after its first anchor', () => {
    const bars = channel(-0.3);
    for (const l of trendlines(bars))
      for (let k = l.i1; k < bars.length; k++)
        l.kind === 'support'
          ? expect(bars[k].low).toBeGreaterThanOrEqual(trendAt(l, k) * 0.996)
          : expect(bars[k].high).toBeLessThanOrEqual(trendAt(l, k) * 1.004);
  });
  it('returns nothing for a series that is too short', () => {
    expect(trendlines([bar(10), bar(11)])).toEqual([]);
  });
});
