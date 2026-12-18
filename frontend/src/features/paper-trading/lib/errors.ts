import { ApiError } from '@/shared/lib/http-client';

const KNOWN = new Set([
  'validation_error',
  'unknown_symbol',
  'market_closed',
  'price_unavailable',
  'calendar_unavailable',
  'insufficient_cash',
  'insufficient_shares',
  'not_settled',
  'too_many_orders',
]);

/** Maps a backend error to a key under the `paper.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
