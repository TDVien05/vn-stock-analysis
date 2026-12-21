'use client';

import { keepPreviousData, useQuery } from '@tanstack/react-query';
import {
  getBoard,
  getCompany,
  getSectors,
  getStock,
  getStockEvents,
  getStocks,
  getStockSeries,
  getStreamingSymbols,
  searchCatalog,
} from '../api/stocks-api';
import type { BoardCriteria, CatalogParams, Sort } from '../types';

export function useStock(symbol: string) {
  return useQuery({
    queryKey: ['stock', symbol],
    queryFn: ({ signal }) => getStock(symbol, signal),
    // A symbol queued for tracking is polled quickly until the worker has data; then a slow fallback.
    refetchInterval: (q) => (q.state.data?.pending ? 4_000 : 30_000),
  });
}

export function useStockList() {
  return useQuery({
    queryKey: ['stocks'],
    queryFn: ({ signal }) => getStocks(signal),
    refetchInterval: 30_000,
  });
}

export function useStockSeries(symbol: string, resolution = '1D') {
  return useQuery({
    queryKey: ['market', 'ohlc', 'STOCK', symbol, resolution],
    queryFn: ({ signal }) => getStockSeries(symbol, resolution, signal),
    // A newly opened symbol has no month bars until the worker has read its history.
    refetchInterval: (q) => (q.state.status === 'error' ? 20_000 : 5 * 60_000),
  });
}

export function useCatalog(params: CatalogParams, { enabled = true } = {}) {
  return useQuery({
    enabled,
    queryKey: ['catalog', params],
    queryFn: ({ signal }) => searchCatalog(params, signal),
    placeholderData: keepPreviousData,
    staleTime: 5 * 60_000, // the listing changes about once a day
  });
}

export function useBoard(params: { criteria: BoardCriteria; q: string; sort: Sort | null; page: number }) {
  return useQuery({
    queryKey: ['board', params],
    queryFn: ({ signal }) => getBoard(params, signal),
    placeholderData: keepPreviousData,
    refetchInterval: 15_000,
  });
}

export function useStreamingSymbols() {
  return useQuery({
    queryKey: ['market', 'streaming'],
    queryFn: ({ signal }) => getStreamingSymbols(signal),
    // The worker moves symbols in and out of the realtime set within seconds of a watchlist change.
    refetchInterval: 15_000,
  });
}

export function useStockEvents(symbol: string) {
  return useQuery({
    queryKey: ['stock-events', symbol],
    queryFn: ({ signal }) => getStockEvents(symbol, signal),
    staleTime: 30 * 60_000, // the worker reads them a few times a day
  });
}

export function useCompany(symbol: string) {
  return useQuery({
    queryKey: ['company', symbol],
    queryFn: ({ signal }) => getCompany(symbol, signal),
    staleTime: 30 * 60_000, // imported by hand, a few times a year
  });
}

export function useSectors() {
  return useQuery({
    queryKey: ['market', 'sectors'],
    queryFn: ({ signal }) => getSectors(signal),
    staleTime: 30 * 60_000,
  });
}
