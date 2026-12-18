import { ApiError } from '@/shared/lib/http-client';

/** Maps a backend error to a key under the `watchlist.errors` i18n namespace. */
export function errorKey(e: unknown): string {
  if (e instanceof ApiError) {
    switch (e.code) {
      case 'name_taken':
      case 'too_many_lists':
      case 'too_many_items':
      case 'unknown_symbol':
      case 'catalog_unavailable':
      case 'validation_error':
      case 'not_found':
        return e.code;
    }
  }
  return 'generic';
}
