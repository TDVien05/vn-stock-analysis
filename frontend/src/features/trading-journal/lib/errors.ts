import { ApiError } from '@/shared/lib/http-client';

const KNOWN = new Set([
  'validation_error',
  'not_found',
  'unknown_symbol',
  'catalog_unavailable',
  'oversell',
  'too_many_trades',
  'too_many_images',
  'image_type',
  'image_too_large',
  'nothing_to_review',
  'llm_not_configured',
  'llm_failed',
  'rate_limited',
  'import_invalid',
  'import_header',
  'import_unreadable',
]);

/** Maps a backend error to a key under the `journal.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
