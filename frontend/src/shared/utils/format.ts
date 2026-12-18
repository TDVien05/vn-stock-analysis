/** Number and date formatting by locale (DESIGN.md B4). Never concatenate numbers by hand. */

export const VN_TIME_ZONE = 'Asia/Ho_Chi_Minh';

export function formatNumber(locale: string, value: number, digits = 0): string {
  return new Intl.NumberFormat(locale, {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(value);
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

/** 706563754 -> "707M" / "707 Tr" by locale. Pair with a full-precision title for exact values. */
export function formatCompact(locale: string, value: number): string {
  return new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(value);
}

/** Short form with a sign, for profit and loss labels on charts. */
export function formatSignedCompact(locale: string, value: number): string {
  return new Intl.NumberFormat(locale, {
    notation: 'compact',
    maximumFractionDigits: 1,
    signDisplay: 'exceptZero',
  }).format(value);
}
