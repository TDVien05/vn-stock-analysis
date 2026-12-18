import { describe, expect, it } from 'vitest';
import { parseThreshold } from './threshold';

describe('parseThreshold', () => {
  it('accepts a comma or a point, refuses grouping, text and values out of range', () => {
    expect(parseThreshold('price_above', ' 47,6 ')).toBe(47.6);
    expect(parseThreshold('price_below', '47.6')).toBe(47.6);
    for (const bad of ['', '0', '-1', '1.234,5', 'abc', '1e3', '100001']) {
      expect(parseThreshold('price_above', bad)).toBeNull();
    }
    expect(parseThreshold('volume_spike', '1,4')).toBeNull();
    expect(parseThreshold('volume_spike', '2')).toBe(2);
    expect(parseThreshold('news', '')).toBe(0);
  });
});
