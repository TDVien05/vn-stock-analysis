import { describe, expect, it } from 'vitest';
import { EMPTY, compact, parseDraft, toDraft } from './criteria';

describe('criteria', () => {
  it('reads numbers in both decimal styles and scales the traded value', () => {
    const { numbers, invalid } = parseDraft({
      ...EMPTY,
      minPrice: '10,5',
      maxChange: '-2.5',
      minValue: '20',
    });
    expect(invalid).toEqual([]);
    expect(numbers).toEqual({ minPrice: 10.5, maxChange: -2.5, minValue: 20e9 });
  });

  it('names fields it cannot use', () => {
    expect(parseDraft({ ...EMPTY, minPrice: '1.000,5', minVolume: '-1' }).invalid).toEqual([
      'minPrice',
      'minVolume',
    ]);
    expect(parseDraft({ ...EMPTY, minPrice: '5', maxPrice: '4' }).invalid).toEqual(['minPrice', 'maxPrice']);
  });

  it('round-trips a saved filter', () => {
    const saved = { marketId: 'STO', minPrice: 10.5, minValue: 1.5e9 };
    const draft = toDraft(saved, 'vi');
    expect(draft.minPrice).toBe('10,5');
    expect(draft.minValue).toBe('1,5');
    expect(compact({ marketId: 'STO', index: undefined, ...parseDraft(draft).numbers })).toEqual(saved);
  });

  it('types the market cap in billion VND and rejects a range turned around', () => {
    const { numbers, invalid } = parseDraft({ ...EMPTY, minCap: '1,5', maxCap: '20' });
    expect(invalid).toEqual([]);
    expect(numbers).toEqual({ minCap: 1.5e9, maxCap: 20e9 });
    expect(toDraft({ minCap: 1.5e9 }, 'vi').minCap).toBe('1,5');
    expect(parseDraft({ ...EMPTY, minCap: '30', maxCap: '20' }).invalid).toEqual(['minCap', 'maxCap']);
  });
});
