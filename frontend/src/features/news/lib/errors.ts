import { ApiError } from '@/shared/lib/http-client';

const KNOWN = new Set([
  'validation_error',
  'unknown_symbol',
  'catalog_unavailable',
  'news_not_configured',
  'news_quota',
  'news_busy',
  'news_failed',
  'no_news',
  'llm_not_configured',
  'llm_failed',
  'rate_limited',
]);

/** Maps a backend error to a key under the `news.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  return e instanceof ApiError && KNOWN.has(e.code) ? e.code : 'generic';
}
