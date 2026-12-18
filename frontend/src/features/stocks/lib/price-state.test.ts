import { describe, expect, it } from 'vitest';
import { changeOf, priceState } from './price-state';

const limits = { reference: 26, ceiling: 27.8, floor: 24.2, status: 'NO_HALT', time: '' };

describe('priceState', () => {
  it('classifies against reference, ceiling and floor', () => {
    expect(priceState(27.8, limits)).toBe('ceil');
    expect(priceState(24.2, limits)).toBe('floor');
    expect(priceState(26.5, limits)).toBe('up');
    expect(priceState(25.5, limits)).toBe('down');
    expect(priceState(26, limits)).toBe('ref');
  });
  it('is unknown without limits', () => {
    expect(priceState(26, null)).toBeNull();
    expect(priceState(26, { ...limits, reference: 0 })).toBeNull();
  });
});

describe('changeOf', () => {
  it('returns absolute and percent change from the reference price', () => {
    const c = changeOf(26.52, limits)!;
    expect(c.abs).toBeCloseTo(0.52);
    expect(c.pct).toBeCloseTo(2);
    expect(changeOf(26, null)).toBeNull();
  });
});
