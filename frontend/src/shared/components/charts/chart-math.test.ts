import { describe, expect, it } from 'vitest';
import { labelIndexes, nearestIndex, niceTicks } from './chart-math';

describe('chart-math', () => {
  it('niceTicks returns round values inside the range', () => {
    const t = niceTicks(1203, 1687, 4);
    expect(t.length).toBeGreaterThanOrEqual(2);
    expect(t.every((v) => v >= 1203 && v <= 1687)).toBe(true);
    expect(t.every((v) => v % 50 === 0 || v % 100 === 0)).toBe(true);
  });

  it('niceTicks handles a flat range', () => {
    expect(niceTicks(5, 5)).toEqual([5]);
  });

  it('labelIndexes spreads labels and keeps both ends', () => {
    expect(labelIndexes(100, 5)).toEqual([0, 25, 50, 74, 99]);
    expect(labelIndexes(3, 5)).toEqual([0, 1, 2]);
    expect(labelIndexes(0, 5)).toEqual([]);
  });

  it('nearestIndex clamps to the data', () => {
    expect(nearestIndex(-50, 10, 100, 11)).toBe(0);
    expect(nearestIndex(60, 10, 100, 11)).toBe(5);
    expect(nearestIndex(999, 10, 100, 11)).toBe(10);
    expect(nearestIndex(5, 10, 100, 1)).toBe(0);
  });
});
