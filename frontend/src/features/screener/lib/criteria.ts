import type { Criteria } from '../types';

export const NUMBERS = [
  'minPrice',
  'maxPrice',
  'minChange',
  'maxChange',
  'minVolume',
  'minValue',
  'minCap',
  'maxCap',
] as const;
export type NumberKey = (typeof NUMBERS)[number];
export type Draft = Record<NumberKey, string>;

/** The traded value and the market cap are typed in billion VND and sent in VND. */
const SCALE: Partial<Record<NumberKey, number>> = { minValue: 1e9, minCap: 1e9, maxCap: 1e9 };

export const EMPTY: Draft = {
  minPrice: '',
  maxPrice: '',
  minChange: '',
  maxChange: '',
  minVolume: '',
  minValue: '',
  minCap: '',
  maxCap: '',
};

/** Saved numbers back into the fields, with the decimal mark of the locale. */
export function toDraft(c: Criteria, locale: string): Draft {
  const d = { ...EMPTY };
  for (const k of NUMBERS) {
    const v = c[k];
    if (v !== undefined) {
      const s = String(v / (SCALE[k] ?? 1));
      d[k] = locale === 'vi' ? s.replace('.', ',') : s;
    }
  }
  return d;
}

/**
 * Reads the fields: "47,6" and "47.6" are the same number, grouping is refused rather than guessed.
 * null names the fields that cannot be used.
 */
export function parseDraft(d: Draft): { numbers: Pick<Criteria, NumberKey>; invalid: NumberKey[] } {
  const numbers: Pick<Criteria, NumberKey> = {};
  const invalid: NumberKey[] = [];
  for (const k of NUMBERS) {
    const s = d[k].trim().replace(',', '.');
    if (s === '') continue;
    const signed = k === 'minChange' || k === 'maxChange';
    if (!(signed ? /^[+-]?\d+(\.\d+)?$/ : /^\d+(\.\d+)?$/).test(s)) invalid.push(k);
    else numbers[k] = Number(s) * (SCALE[k] ?? 1);
  }
  const { minPrice, maxPrice, minChange, maxChange, minCap, maxCap } = numbers;
  if (minPrice !== undefined && maxPrice !== undefined && minPrice > maxPrice)
    invalid.push('minPrice', 'maxPrice');
  if (minChange !== undefined && maxChange !== undefined && minChange > maxChange)
    invalid.push('minChange', 'maxChange');
  if (minCap !== undefined && maxCap !== undefined && minCap > maxCap) invalid.push('minCap', 'maxCap');
  return { numbers, invalid };
}

/** Drops unset keys, so "nothing chosen" is an empty object. */
export function compact(c: Criteria): Criteria {
  return Object.fromEntries(Object.entries(c).filter(([, v]) => v !== undefined && v !== '')) as Criteria;
}
