'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth';
import {
  addSymbol,
  createWatchlist,
  deleteWatchlist,
  getWatchlists,
  removeSymbol,
  renameWatchlist,
} from '../api/watchlist-api';
import type { Watchlist } from '../types';

const KEY = ['watchlists'] as const;

/** The signed-in user's lists. Disabled for guests. */
export function useWatchlists() {
  const { isAuthenticated } = useSession();
  return useQuery({ queryKey: KEY, queryFn: ({ signal }) => getWatchlists(signal), enabled: isAuthenticated });
}

/** Mutations write the server's answer straight into the cache. */
export function useWatchlistActions() {
  const qc = useQueryClient();
  const put = (w: Watchlist) =>
    qc.setQueryData<Watchlist[]>(KEY, (old) => (old ? old.map((x) => (x.id === w.id ? w : x)) : [w]));
  // Realtime membership changes within seconds of a change, so refresh that list soon.
  const refreshStreaming = () => qc.invalidateQueries({ queryKey: ['market', 'streaming'] });

  return {
    create: useMutation({
      mutationFn: createWatchlist,
      onSuccess: (w) => qc.setQueryData<Watchlist[]>(KEY, (old) => [...(old ?? []), w]),
    }),
    rename: useMutation({
      mutationFn: (v: { id: string; name: string }) => renameWatchlist(v.id, v.name),
      onSuccess: put,
    }),
    remove: useMutation({
      mutationFn: deleteWatchlist,
      onSuccess: (_, id) => {
        qc.setQueryData<Watchlist[]>(KEY, (old) => old?.filter((x) => x.id !== id));
        void refreshStreaming();
      },
    }),
    add: useMutation({
      mutationFn: (v: { id: string; symbol: string }) => addSymbol(v.id, v.symbol),
      onSuccess: (w) => {
        put(w);
        void qc.invalidateQueries({ queryKey: ['stocks'] });
        setTimeout(() => void refreshStreaming(), 4_000); // after the worker's debounce
      },
    }),
    removeSymbol: useMutation({
      mutationFn: (v: { id: string; symbol: string }) => removeSymbol(v.id, v.symbol),
      onSuccess: (w) => {
        put(w);
        setTimeout(() => void refreshStreaming(), 4_000);
      },
    }),
  };
}
