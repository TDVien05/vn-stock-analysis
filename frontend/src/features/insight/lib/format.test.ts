import { describe, expect, it } from 'vitest';
import { signTone } from './format';

describe('signTone', () => {
  it('colours a rise and a fall with the price colours', () => {
    expect(signTone(1.2)).toBe('text-price-up');
    expect(signTone(-1.2)).toBe('text-price-down');
  });

  it('uses the reference colour when the shown value is zero, so +0.04 and -0.04 count as unchanged', () => {
    expect(signTone(0)).toBe('text-price-ref');
    expect(signTone(0.04)).toBe('text-price-ref');
    expect(signTone(-0.04)).toBe('text-price-ref');
  });

  it('has no colour for a missing value', () => {
    expect(signTone(null)).toBeUndefined();
    expect(signTone(undefined)).toBeUndefined();
  });
});
