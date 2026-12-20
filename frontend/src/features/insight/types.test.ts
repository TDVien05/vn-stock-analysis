import { describe, expect, it } from 'vitest';
import { analysisSchema, criterionSchema, snapshotSchema } from './types';

const criterion = {
  code: 'trend_long',
  status: 'partial',
  checks: [{ code: 'close_above_sma200', pass: true, values: [{ name: 'close', value: 10 }] }],
};

describe('insight schemas', () => {
  it('reads a criterion with its checks and refuses an unknown status', () => {
    expect(criterionSchema.parse(criterion).checks[0].values[0]).toEqual({ name: 'close', value: 10 });
    expect(() => criterionSchema.parse({ ...criterion, status: 'great' })).toThrow();
  });

  it('wants the grades of all three styles in a snapshot', () => {
    const base = { symbol: 'FPT', data: { state: 'closed', sessionDate: '' } };
    const bad = snapshotSchema.safeParse({ ...base, technical: {}, criteria: { long_term: [criterion] } });
    expect(bad.success).toBe(false);
  });

  it('defaults the volume basis for readings saved before it existed', () => {
    const r = analysisSchema.shape.technical.unwrap().shape;
    expect(r.volumeBasis.parse(undefined)).toBe('full_day');
    expect(r.volumeAsOf.parse(undefined)).toBeNull();
    expect(r.volumeBasis.parse('same_time')).toBe('same_time');
  });
});
