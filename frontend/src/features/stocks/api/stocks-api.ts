import { apiFetch } from '@/shared/lib/http-client';
import {
  catalogPageSchema,
  seriesSchema,
  streamingSchema,
  stockSchema,
  stocksResponseSchema,
  type CatalogPage,
  type CatalogParams,
  type Series,
  type Stock,
} from '../types';

// Market data is public and served from the backend cache (the worker talks to DNSE, never the browser).

export function getStock(symbol: string, signal?: AbortSignal): Promise<Stock> {
  return apiFetch(`/market/stocks/${encodeURIComponent(symbol)}`, {
    schema: stockSchema,
    auth: false,
    signal,
  });
}

export async function getStocks(signal?: AbortSignal): Promise<Stock[]> {
  const r = await apiFetch('/market/stocks', { schema: stocksResponseSchema, auth: false, signal });
  return r.stocks;
}

export function getStockSeries(symbol: string, resolution: string, signal?: AbortSignal): Promise<Series> {
  const q = new URLSearchParams({ type: 'STOCK', symbol, resolution });
  return apiFetch(`/market/ohlc?${q}`, { schema: seriesSchema, auth: false, signal });
}

export const CATALOG_PAGE_SIZE = 30;

/** Search the full listing (served from the backend cache). */
export function searchCatalog(p: CatalogParams, signal?: AbortSignal): Promise<CatalogPage> {
  const q = new URLSearchParams({ page: String(p.page), pageSize: String(CATALOG_PAGE_SIZE) });
  if (p.q) q.set('q', p.q);
  if (p.marketId) q.set('marketId', p.marketId);
  if (p.groupId) q.set('groupId', p.groupId);
  if (p.index) q.set('index', p.index);
  return apiFetch(`/market/catalog?${q}`, { schema: catalogPageSchema, auth: false, signal });
}

/** Symbols that currently receive realtime data (the others refresh over REST only). */
export async function getStreamingSymbols(signal?: AbortSignal): Promise<string[]> {
  const r = await apiFetch('/market/streaming', { schema: streamingSchema, auth: false, signal });
  return r.symbols;
}
