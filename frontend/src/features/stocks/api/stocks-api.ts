import { ApiError, apiBlob, apiFetch } from '@/shared/lib/http-client';
import {
  boardPageSchema,
  catalogPageSchema,
  companySchema,
  eventsSchema,
  importErrorSchema,
  importResultSchema,
  sectorsSchema,
  seriesSchema,
  streamingSchema,
  stockSchema,
  stocksResponseSchema,
  type BoardCriteria,
  type BoardPage,
  type CatalogPage,
  type CatalogParams,
  type Series,
  type Sort,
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

export const BOARD_PAGE_SIZE = 50;

/** The whole listing with prices: live for tracked symbols, end of day for the rest. sort null: best match. */
export function getBoard(
  p: { criteria: BoardCriteria; q: string; sort: Sort | null; page: number },
  signal?: AbortSignal,
): Promise<BoardPage> {
  const q = new URLSearchParams({ page: String(p.page), pageSize: String(BOARD_PAGE_SIZE) });
  if (p.q) q.set('q', p.q);
  if (p.sort) {
    q.set('sort', p.sort.key);
    q.set('dir', p.sort.desc ? 'desc' : 'asc');
  }
  for (const [k, v] of Object.entries(p.criteria)) if (v !== undefined && v !== '') q.set(k, String(v));
  return apiFetch(`/market/board?${q}`, { schema: boardPageSchema, auth: false, signal });
}

/** Symbols that currently receive realtime data (the others refresh over REST only). */
export async function getStreamingSymbols(signal?: AbortSignal): Promise<string[]> {
  const r = await apiFetch('/market/streaming', { schema: streamingSchema, auth: false, signal });
  return r.symbols;
}

/** Upcoming dividends, rights and meetings (no past ones). */
export function getStockEvents(symbol: string, signal?: AbortSignal) {
  return apiFetch(`/market/stocks/${encodeURIComponent(symbol)}/events`, {
    schema: eventsSchema,
    auth: false,
    signal,
  });
}

/** The imported company profile; a symbol without one answers 404 (ApiError code not_found). */
export function getCompany(symbol: string, signal?: AbortSignal) {
  return apiFetch(`/market/stocks/${encodeURIComponent(symbol)}/company`, {
    schema: companySchema,
    auth: false,
    signal,
  });
}

export async function getSectors(signal?: AbortSignal) {
  return (await apiFetch('/market/sectors', { schema: sectorsSchema, auth: false, signal })).items;
}

// Admin only: the backend checks the role on every call.
export function getCompanyTemplate(locale: string): Promise<Blob> {
  return apiBlob(`/admin/market/company/template?locale=${encodeURIComponent(locale)}`);
}

export function importCompanies(file: File, dryRun: boolean) {
  return apiFetch(`/admin/market/company/import?dryRun=${dryRun}`, {
    method: 'POST',
    body: file,
    schema: importResultSchema,
  });
}

/** The rejected lines of an import, or null when the error is about something else. */
export function importErrorRows(e: unknown) {
  if (!(e instanceof ApiError) || e.code !== 'import_invalid') return null;
  const parsed = importErrorSchema.safeParse(e.body);
  return parsed.success ? { rows: parsed.data.rows, count: parsed.data.errorCount } : null;
}
