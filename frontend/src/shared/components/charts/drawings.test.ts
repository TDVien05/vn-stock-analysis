import { describe, expect, it } from 'vitest';
import {
  channelPoint,
  indexOfTime,
  moveDrawing,
  movePoint,
  parseDrawings,
  timeAtIndex,
  type Drawing,
} from './drawings';

const DAY = 86_400;
const daily = Array.from({ length: 10 }, (_, i) => 1_700_000_000 + i * DAY);
const weekly = [0, 7, 14, 21].map((d) => 1_700_000_000 + d * DAY);

describe('indexOfTime / timeAtIndex', () => {
  it('are inverses inside, between bars and outside both ends', () => {
    for (const i of [0, 2.5, 5, 9, 9.25, -3, -0.5, 12.75]) {
      expect(indexOfTime(daily, timeAtIndex(daily, i))).toBeCloseTo(i, 9);
    }
  });

  it('place a daily time between the right weekly bars', () => {
    const day10 = 1_700_000_000 + 10 * DAY;
    // Between the bars at day 7 (index 1) and day 14 (index 2): 3 of 7 days in.
    expect(indexOfTime(weekly, day10)).toBeCloseTo(1 + 3 / 7, 9);
  });

  it('give no NaN for empty and one-element histories', () => {
    expect(Number.isNaN(indexOfTime([], 1_700_000_000))).toBe(false);
    expect(Number.isNaN(timeAtIndex([], 3))).toBe(false);
    expect(indexOfTime([daily[0]], daily[0] + DAY)).toBeCloseTo(1, 9);
    expect(timeAtIndex([daily[0]], 2)).toBe(daily[0] + 2 * DAY);
  });
});

describe('channelPoint', () => {
  it('gives the parallel line price for a sloped base line', () => {
    const a = { time: daily[1], price: 10 };
    const b = { time: daily[5], price: 14 };
    // The base line at index 3 is 12; the pointer is 8 above it, so the parallel line sits at 18 at a.
    const c = channelPoint(daily, a, b, { index: 3, price: 20 });
    expect(c).toEqual({ time: a.time, price: 18 });
  });

  it('uses the offset from a when a and b share a bar', () => {
    const a = { time: daily[2], price: 10 };
    const c = channelPoint(daily, a, { time: daily[2], price: 30 }, { index: 6, price: 15 });
    expect(c).toEqual({ time: a.time, price: 15 });
    expect(Number.isFinite(c.price)).toBe(true);
  });
});

describe('moveDrawing and movePoint', () => {
  const trend: Drawing = {
    id: 't',
    kind: 'trend',
    points: [
      { time: daily[3], price: 10 },
      { time: daily[7], price: 20 },
    ],
  };

  it('moveDrawing shifts every point by whole bars and the price difference', () => {
    const moved = moveDrawing(trend, daily, 2, 1.5);
    expect(moved.id).toBe('t');
    expect(moved.points).toEqual([
      { time: daily[5], price: 11.5 },
      { time: daily[9], price: 21.5 },
    ]);
  });

  it('movePoint on a channel keeps the third point on the first one time, at the same offset', () => {
    const channel: Drawing = {
      id: 'c',
      kind: 'channel',
      points: [
        { time: daily[1], price: 10 },
        { time: daily[5], price: 14 },
        { time: daily[1], price: 18 }, // offset +8
      ],
    };
    const moved0 = movePoint(channel, 0, { time: daily[2], price: 11 });
    expect(moved0.points[0]).toEqual({ time: daily[2], price: 11 });
    expect(moved0.points[2]).toEqual({ time: daily[2], price: 19 });
    expect(moved0.points[1]).toEqual(channel.points[1]);

    const moved2 = movePoint(channel, 2, { time: daily[8], price: 25 });
    expect(moved2.points[2]).toEqual({ time: daily[1], price: 25 });
    expect(moved2.points[0]).toEqual(channel.points[0]);
  });
});

describe('parseDrawings', () => {
  it('returns nothing for missing, broken or non-array data', () => {
    expect(parseDrawings(null)).toEqual([]);
    expect(parseDrawings('{not json')).toEqual([]);
    expect(parseDrawings('{"id":"x"}')).toEqual([]);
  });

  it('drops only the invalid items', () => {
    const good = { id: 'a', kind: 'trend', points: [{ time: 1, price: 2 }, { time: 3, price: 4 }] };
    const raw = JSON.stringify([
      good,
      { id: 'b', kind: 'wedge', points: [{ time: 1, price: 2 }] }, // unknown kind
      { id: 'c', kind: 'trend', points: [{ time: 1, price: 2 }] }, // one point, needs two
      { id: 'd', kind: 'level', points: [{ time: 1, price: '2' }] }, // price is not a number
      { id: 'e', kind: 'level', points: [{ time: 1, price: 2 }] },
    ]);
    expect(parseDrawings(raw)).toEqual([good, { id: 'e', kind: 'level', points: [{ time: 1, price: 2 }] }]);
  });
});
