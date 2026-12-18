import { ApiError } from '@/shared/lib/http-client';

const KNOWN = new Set([
  'validation_error',
  'unknown_symbol',
  'too_many_alerts',
  'duplicate_alert',
  'already_met',
  'catalog_unavailable',
]);

/** Maps a backend error to a key under the `alerts.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
