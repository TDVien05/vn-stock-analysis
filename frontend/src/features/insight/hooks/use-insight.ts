import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useLocale } from 'next-intl';
import { useEffect, useRef } from 'react';
import { ApiError } from '@/shared/lib/http-client';
import { analyze, ask, getSnapshot } from '../api/insight-api';
import type { Style } from '../types';

/** While the worker catches up (stale data or a symbol it has not fetched yet) poll fast, then slow down. */
const CATCH_UP_MS = 5_000;
const CATCH_UP_TRIES = 12;
const IDLE_MS = 60_000;

export function useSnapshot(symbol: string | null) {
  const qc = useQueryClient();
  const q = useQuery({
    queryKey: ['insight', 'snapshot', symbol],
    // "No data" is an answer (null), not a failure: as an error, every poll would flash the loading state.
    queryFn: ({ signal }) =>
      getSnapshot(symbol as string, signal).catch((e: unknown) => {
        if (e instanceof ApiError && e.code === 'no_data') return null;
        throw e;
      }),
    enabled: symbol !== null,
    staleTime: 60_000,
    retry: (count, e) => !(e instanceof ApiError && e.status < 500) && count < 2,
    refetchInterval: (query) => {
      const { data, dataUpdateCount } = query.state;
      const waiting = data === null || data?.data.state === 'stale';
      return waiting && dataUpdateCount < CATCH_UP_TRIES ? CATCH_UP_MS : IDLE_MS;
    },
  });

  // New bars arrived: the price chart reads the same daily bars under its own key.
  const last = q.data ? `${q.data.technical.lastDate}|${q.data.data.state}` : null;
  const seen = useRef<string | null>(null);
  useEffect(() => {
    if (last !== null && seen.current !== null && seen.current !== last) {
      void qc.invalidateQueries({ queryKey: ['market', 'ohlc', 'STOCK', symbol] });
    }
    seen.current = last;
  }, [last, qc, symbol]);

  return q;
}

export function useAnalyze(symbol: string | null) {
  const locale = useLocale();
  return useMutation({
    mutationFn: (v: { style: Style; margin: boolean }) => analyze(symbol as string, { ...v, locale }),
  });
}

export function useAsk(symbol: string) {
  const locale = useLocale();
  return useMutation({ mutationFn: (question: string) => ask(symbol, { question, locale }) });
}
