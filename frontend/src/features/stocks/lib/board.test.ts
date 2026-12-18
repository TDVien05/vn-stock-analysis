import { describe, expect, it } from 'vitest';
import type { Stock } from '../types';
import { nextSort, sortRows, toRow } from './board';

const stock = (symbol: string, last: number | null, volume = 0): Stock => ({
  symbol,
  instrument: null,
  limits: { reference: 10, ceiling: 10.7, floor: 9.3, status: '', time: '2026-12-11T01:00:00Z' },
  price:
    last === null
      ? null
      : { last, quantity: 0, open: 0, high: 0, low: 0, volume, value: 0, time: '2026-12-11T07:45:00Z' },
  quote: null,
  trades: [],
  foreign: null,
  previousClose: 9.5,
  pending: false,
});

describe('board rows', () => {
  it('measures against the session of the trade', () => {
    expect(toRow(stock('A', 10.5))).toMatchObject({ reference: 10, ceiling: 10.7, day: '2026-12-11' });
    expect(toRow(stock('A', 10.5)).changePct).toBeCloseTo(5);
    const rolled = { ...stock('A', 10), limits: { ...stock('A', 10).limits!, time: '2026-12-11T13:00:00Z' } };
    expect(toRow(rolled)).toMatchObject({ reference: 9.5, ceiling: null, floor: null });
    expect(toRow(stock('A', null))).toMatchObject({ price: null, changePct: null, volume: null, day: '' });
  });

  it('sorts unknown values last both ways, ties by symbol', () => {
    const rows = [stock('C', 10, 5), stock('B', null), stock('A', 10, 7), stock('D', 11, 5)].map(toRow);
    const order = (key: 'price' | 'volume', desc: boolean) => sortRows(rows, { key, desc }).map((r) => r.symbol).join('');
    expect(order('price', false)).toBe('ACDB');
    expect(order('price', true)).toBe('DACB');
    expect(order('volume', true)).toBe('ACDB');
  });

  it('toggles direction on the same column', () => {
    expect(nextSort(null, 'volume')).toEqual({ key: 'volume', desc: true });
    expect(nextSort({ key: 'volume', desc: true }, 'volume').desc).toBe(false);
    expect(nextSort({ key: 'volume', desc: true }, 'symbol').desc).toBe(false);
  });
});
