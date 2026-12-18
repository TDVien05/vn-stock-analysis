import { describe, expect, it } from 'vitest';
import { cutRange } from './index-range';

/** A bar at 09:15 Vietnam time on the given date. */
const bar = (date: string) => ({ time: Date.parse(`${date}T09:15:00+07:00`) / 1000 });
const dates = (bars: { time: number }[]) =>
  bars.map((b) => new Date((b.time + 7 * 3600) * 1000).toISOString().slice(0, 10));

describe('cutRange', () => {
  const bars = ['2026-11-13', '2026-11-16', '2026-12-04', '2026-12-07', '2026-12-11', '2026-12-14'].map(bar);

  it('takes one calendar week back from the last bar, both ends included', () => {
    expect(dates(cutRange(bars, '1W'))).toEqual(['2026-12-07', '2026-12-11', '2026-12-14']);
  });

  it('takes one calendar month back from the last bar', () => {
    expect(dates(cutRange(bars, '1M'))[0]).toBe('2026-11-16');
  });

  it('clamps the month start when the earlier month is shorter', () => {
    const march = ['2027-02-26', '2027-02-28', '2027-03-31'].map(bar);
    expect(dates(cutRange(march, '1M'))).toEqual(['2027-02-28', '2027-03-31']);
  });

  it('counts sessions for the daily ranges', () => {
    const many = Array.from({ length: 100 }, (_, i) => ({ time: i * 86400 }));
    expect(cutRange(many, '3M')).toHaveLength(66);
    expect(cutRange(many, '1Y')).toHaveLength(100);
    expect(cutRange([], '1W')).toEqual([]);
  });
});
