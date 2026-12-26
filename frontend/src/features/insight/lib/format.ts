import { ApiError } from '@/shared/lib/http-client';

type N = number | null | undefined;

const ok = (v: N): v is number => v !== null && v !== undefined && Number.isFinite(v);

/** A price in thousand VND, as DNSE reports it: 47.6 -> "47,6" (vi). */
export function formatPrice(locale: string, v: N): string {
  return ok(v)
    ? new Intl.NumberFormat(locale, { minimumFractionDigits: 2, maximumFractionDigits: 2 }).format(v)
    : '—';
}

/** A value already in percent, signed: 2.8 -> "+2,8%". */
export function formatSignedPct(locale: string, v: N): string {
  return ok(v)
    ? new Intl.NumberFormat(locale, {
        style: 'percent',
        maximumFractionDigits: 1,
        signDisplay: 'exceptZero',
      }).format(v / 100)
    : '—';
}

/** A value already in percent, unsigned: 3.7 -> "3,7%". */
export function formatPct(locale: string, v: N): string {
  return ok(v)
    ? new Intl.NumberFormat(locale, { style: 'percent', maximumFractionDigits: 2 }).format(v / 100)
    : '—';
}

export function formatNumber(locale: string, v: N, digits = 2): string {
  return ok(v) ? new Intl.NumberFormat(locale, { maximumFractionDigits: digits }).format(v) : '—';
}

/** A signed plain number: 5.2 -> "+5,2". */
export function formatSigned(locale: string, v: number): string {
  return new Intl.NumberFormat(locale, { maximumFractionDigits: 1, signDisplay: 'exceptZero' }).format(v);
}

/** Colour class of a price change by the sign shown (one decimal, so +0.04 counts as unchanged). */
export function signTone(v: N): string | undefined {
  if (!ok(v)) return undefined;
  const shown = Math.round(v * 10);
  return shown > 0 ? 'text-price-up' : shown < 0 ? 'text-price-down' : 'text-price-ref';
}

const KNOWN = new Set([
  'no_data',
  'llm_not_configured',
  'llm_failed',
  'advice_blocked',
  'answer_unverified',
  'rate_limited',
  'validation_error',
  'unauthorized',
]);

/** Maps a backend error to a key under `insight.errors`. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
