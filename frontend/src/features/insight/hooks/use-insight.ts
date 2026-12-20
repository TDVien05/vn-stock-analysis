import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useLocale } from 'next-intl';
import { useEffect, useRef } from 'react';
import { ApiError } from '@/shared/lib/http-client';
import { useSession } from '@/features/auth';
import {
  analyze,
  ask,
  deleteSaved,
  getChart,
  getSaved,
  getSnapshot,
  listSaved,
  uploadChart,
} from '../api/insight-api';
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

/**
 * The chart picture is passed through the variables and kept here, in the mutation's own onSuccess: the one given
 * to mutate() is skipped when the component is gone (symbol, page or language changed while the AI worked),
 * which would lose the picture of a reading already paid for.
 */
export function useAnalyze(symbol: string | null) {
  const locale = useLocale();
  const qc = useQueryClient();
  const { user } = useSession();
  return useMutation({
    mutationFn: ({ style, margin }: AnalyzeVars) => analyze(symbol as string, { style, margin, locale }),
    onSuccess: (next, { picture, onChartMissing }) => {
      void qc.invalidateQueries({ queryKey: ['insight', 'saved'] });
      if (!next.savedId || next.hasChart) return;
      const id = next.savedId;
      void picture
        .then((png) => (png ? uploadChart(id, png) : Promise.reject(new Error('no picture'))))
        .then(() => {
          void qc.invalidateQueries({ queryKey: ['insight', 'saved'] });
          // An open copy of this reading was cached without its picture and never refetches by itself.
          void qc.invalidateQueries({ queryKey: ['insight', 'saved-one', user?.id, id] });
        })
        .catch(() => onChartMissing());
    },
  });
}

type AnalyzeVars = {
  style: Style;
  margin: boolean;
  /** The chart as it was when the button was pressed; null when it cannot be drawn. Never rejects. */
  picture: Promise<Blob | null>;
  /** Called when the picture could not be kept: the screen, if still there, says so. */
  onChartMissing: () => void;
};

export function useAsk(symbol: string) {
  const locale = useLocale();
  return useMutation({ mutationFn: (question: string) => ask(symbol, { question, locale }) });
}

// Saved keys start with the user id, so a second account in the same tab never sees cached readings.

export function useSavedList(symbol: string) {
  const { user } = useSession();
  return useQuery({
    queryKey: ['insight', 'saved', user?.id, symbol],
    queryFn: ({ signal }) => listSaved(symbol, signal),
    enabled: Boolean(user),
  });
}

export function useSavedReading(id: string | null) {
  const { user } = useSession();
  return useQuery({
    queryKey: ['insight', 'saved-one', user?.id, id],
    queryFn: ({ signal }) => getSaved(id as string, signal),
    enabled: Boolean(user) && id !== null,
    staleTime: Infinity, // a saved reading never changes
  });
}

export function useSavedChart(id: string, enabled: boolean) {
  const { user } = useSession();
  return useQuery({
    queryKey: ['insight', 'saved-chart', user?.id, id],
    queryFn: ({ signal }) => getChart(id, signal),
    enabled: Boolean(user) && enabled,
    staleTime: Infinity,
  });
}

export function useDeleteSaved() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: deleteSaved,
    onSuccess: () => qc.invalidateQueries({ queryKey: ['insight', 'saved'] }),
  });
}
