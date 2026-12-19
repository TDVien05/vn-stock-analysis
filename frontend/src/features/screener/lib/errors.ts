import { ApiError } from '@/shared/lib/http-client';

const KNOWN = new Set(['validation_error', 'name_taken', 'too_many_filters']);

/** Maps a backend error to a key under the `screener.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
