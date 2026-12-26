/** Number and date formatting by locale (DESIGN.md B4). Never concatenate numbers by hand. */

export const VN_TIME_ZONE = 'Asia/Ho_Chi_Minh';

export function formatNumber(locale: string, value: number, digits = 0): string {
  return new Intl.NumberFormat(locale, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(value);
}

/** Whole VND amount; the sign never wraps to a line of its own. */
export function formatVnd(locale: string, value: number): string {
  return `${formatNumber(locale, value)}\u00a0₫`;
}

export function formatSigned(locale: string, value: number, digits = 2): string {
  return new Intl.NumberFormat(locale, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
    signDisplay: 'exceptZero',
  }).format(value);
}

export function formatDateTime(locale: string, iso: string | Date): string {
  return new Intl.DateTimeFormat(locale, {
    dateStyle: 'short',
    timeStyle: 'short',
    timeZone: VN_TIME_ZONE,
  }).format(typeof iso === 'string' ? new Date(iso) : iso);
}

export function formatDate(
  locale: string,
  iso: string | Date | number,
  opts: Intl.DateTimeFormatOptions = { dateStyle: 'medium' },
): string {
  const d = typeof iso === 'number' ? new Date(iso * 1000) : typeof iso === 'string' ? new Date(iso) : iso;
  return new Intl.DateTimeFormat(locale, { ...opts, timeZone: VN_TIME_ZONE }).format(d);
}

// The short forms Intl has for Vietnamese (N, Tr, T, NT) are easy to mix up, so the units are named here.
const VI_UNITS = [
  [1e9, 'tỷ'],
  [1e6, 'tr'],
  [1e3, 'nghìn'],
] as const;

function compactNumber(locale: string, value: number, signDisplay: 'auto' | 'exceptZero'): string {
  const opts = { maximumFractionDigits: 1, signDisplay } as const;
  if (locale !== 'vi') return new Intl.NumberFormat(locale, { ...opts, notation: 'compact' }).format(value);
  const abs = Math.abs(value);
  // 0.99995: what would round up to "1.000 nghìn" is "1 tr".
  const [size, unit] = VI_UNITS.find(([n]) => abs >= n * 0.99995) ?? [1, ''];
  const digits = abs / size >= 1000 ? 0 : 1;
  const number = new Intl.NumberFormat(locale, { ...opts, maximumFractionDigits: digits }).format(value / size);
  return unit ? `${number}\u00a0${unit}` : number;
}

/** 706563754 -> "706.6M" / "706,6 tr" by locale. Pair with a full-precision title for exact values. */
export function formatCompact(locale: string, value: number): string {
  return compactNumber(locale, value, 'auto');
}

/** Short form with a sign, for profit and loss labels on charts. */
export function formatSignedCompact(locale: string, value: number): string {
  return compactNumber(locale, value, 'exceptZero');
}
