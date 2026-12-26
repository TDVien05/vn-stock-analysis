import { describe, expect, it } from 'vitest';
import { formatCompact, formatSignedCompact, formatVnd } from './format';

const NBSP = '\u00a0';

it('formatVnd keeps the currency sign on the line of the number', () => {
  expect(formatVnd('vi', 1234567)).toBe(`1.234.567${NBSP}₫`);
  expect(formatVnd('en', -500)).toBe(`-500${NBSP}₫`);
});

describe('formatCompact', () => {
  it('uses thousands for values below one million (vi)', () => {
    expect(formatCompact('vi', 828400)).toBe(`828,4${NBSP}nghìn`);
  });

  it('uses millions for values below one billion (vi)', () => {
    expect(formatCompact('vi', 673800000)).toBe(`673,8${NBSP}tr`);
  });

  it('uses tỷ for billions (vi)', () => {
    expect(formatCompact('vi', 3.9e9)).toBe(`3,9${NBSP}tỷ`);
  });

  it('keeps 1.000 tỷ instead of rolling over to a new unit (vi)', () => {
    expect(formatCompact('vi', 1e12)).toBe(`1.000${NBSP}tỷ`);
  });

  it('rounds 999999 up to 1 tr rather than 1.000 nghìn (vi)', () => {
    expect(formatCompact('vi', 999999)).toBe(`1${NBSP}tr`);
  });

  it('leaves small numbers without a unit (vi)', () => {
    expect(formatCompact('vi', 100)).toBe('100');
    expect(formatCompact('vi', 0)).toBe('0');
  });

  it('keeps the minus sign on negative values (vi)', () => {
    expect(formatCompact('vi', -8.1e6)).toBe(`-8,1${NBSP}tr`);
  });

  it('uses Intl compact notation for other locales', () => {
    expect(formatCompact('en', 673800000)).toBe('673.8M');
  });
});

describe('formatSignedCompact', () => {
  it('always shows the sign for gains (vi)', () => {
    expect(formatSignedCompact('vi', 4400000)).toBe(`+4,4${NBSP}tr`);
  });
});
