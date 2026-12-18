'use client';

import { useQuery } from '@tanstack/react-query';
import { getIndexSeries, getIndexSnapshot, getMarketStatus } from '../api/market-api';

export function useIndexSnapshot(name: string) {
  return useQuery({
    queryKey: ['market', 'index', name],
    queryFn: ({ signal }) => getIndexSnapshot(name, signal),
    refetchInterval: 15_000,
  });
}

export function useIndexSeries(symbol: string, resolution = '1D') {
  return useQuery({
    queryKey: ['market', 'ohlc', 'INDEX', symbol, resolution],
    queryFn: ({ signal }) => getIndexSeries(symbol, resolution, signal),
    // Intraday bars are refreshed by the worker every minute while the market trades.
    refetchInterval: resolution === '1D' ? 5 * 60_000 : 60_000,
  });
}

export function useMarketStatus() {
  return useQuery({
    queryKey: ['market', 'status'],
    queryFn: ({ signal }) => getMarketStatus(signal),
    refetchInterval: 30_000,
  });
}
