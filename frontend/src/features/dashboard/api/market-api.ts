import { apiFetch } from '@/shared/lib/http-client';
import {
  indexSnapshotSchema,
  marketStatusSchema,
  seriesSchema,
  type IndexSnapshot,
  type MarketStatus,
  type Series,
} from '../types';

// Market data is public and served from the backend cache (the worker talks to DNSE, never the browser).

export function getIndexSnapshot(name: string, signal?: AbortSignal): Promise<IndexSnapshot> {
  return apiFetch(`/market/indices/${encodeURIComponent(name)}`, {
    schema: indexSnapshotSchema,
    auth: false,
    signal,
  });
}

export function getIndexSeries(symbol: string, resolution: string, signal?: AbortSignal): Promise<Series> {
  const q = new URLSearchParams({ type: 'INDEX', symbol, resolution });
  return apiFetch(`/market/ohlc?${q}`, { schema: seriesSchema, auth: false, signal });
}

/** Whether the market is open, from the worker's trading calendar (DNSE working dates + trading session). */
export function getMarketStatus(signal?: AbortSignal): Promise<MarketStatus> {
  return apiFetch('/market/status', { schema: marketStatusSchema, auth: false, signal });
}
