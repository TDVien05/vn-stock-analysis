import { apiFetch } from '@/shared/lib/http-client';
import { digestSchema, summarySchema, type Digest, type Summary } from '../types';

/** Recent articles about a symbol. Signed-in users only: a fresh search spends the backend's quota. */
export function getNews(symbol: string, signal?: AbortSignal): Promise<Digest> {
  return apiFetch(`/news/${encodeURIComponent(symbol)}`, { schema: digestSchema, signal });
}

/** AI summary of the top articles. Costs money per call, so it only runs when the user asks. */
export function summarizeNews(symbol: string, locale: string): Promise<Summary> {
  return apiFetch(`/news/${encodeURIComponent(symbol)}/summary`, {
    method: 'POST',
    body: { locale },
    schema: summarySchema,
  });
}
