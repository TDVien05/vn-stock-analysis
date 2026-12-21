import { describe, expect, it } from 'vitest';
import type { Technical } from '../types';
import { moved, readingOutdated } from './moved';

const base = { lastDate: '2026-12-11', lastClose: 100, rsi14: 50, sma20: 98, sma50: 95, sma200: 90 } as Technical;
const edit = (p: Partial<Technical>): Technical => ({ ...base, ...p });

describe('moved', () => {
  it.each([
    ['the same numbers', {}, false],
    ['a small drift', { lastClose: 101.9, rsi14: 55 }, false],
    ['a close more than 2% higher', { lastClose: 102.1 }, true],
    ['a close more than 2% lower', { lastClose: 97.9, sma20: 90 }, true],
    ['RSI under 30', { rsi14: 29.9 }, true],
    ['RSI over 70', { rsi14: 70.1 }, true],
    ['RSI moving inside 30 to 70', { rsi14: 69.9 }, false],
    ['close crossing SMA20', { sma20: 100.5 }, true],
    ['close crossing SMA50', { sma50: 101 }, true],
    ['close crossing SMA200', { sma200: 101 }, true],
    ['RSI disappearing', { rsi14: null }, true],
    ['SMA200 disappearing', { sma200: null }, true],
  ])('%s -> %s', (_, change, want) => {
    expect(moved(base, edit(change))).toBe(want);
  });

  it('counts an indicator that appears as a move', () => {
    expect(moved(edit({ sma200: null }), base)).toBe(true);
  });
});

describe('readingOutdated', () => {
  it('is true when the last bar changed even if the numbers match', () => {
    expect(readingOutdated(base, edit({ lastDate: '2026-12-12' }))).toBe(true);
    expect(readingOutdated(base, base)).toBe(false);
  });
});
