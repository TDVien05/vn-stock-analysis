'use client';

import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth';
import { ApiError } from '@/shared/lib/http-client';
import * as api from '../api/journal-api';
import type { Filters, TradeInput } from '../types';

// Every key starts with the user id, so a second account in the same tab never sees cached trades.

export function useJournal(filters: Filters) {
  const { user } = useSession();
  return useQuery({
    queryKey: ['journal', user?.id, filters],
    queryFn: ({ signal }) => api.getJournal(filters, signal),
    enabled: Boolean(user),
    placeholderData: keepPreviousData,
    refetchInterval: 60_000, // open positions follow the market price
    retry: (n, e) => !(e instanceof ApiError && e.status !== 0) && n < 2,
  });
}

export function useJournalActions() {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: ['journal'] });
  return {
    refresh,
    save: useMutation({
      mutationFn: ({ input, id }: { input: TradeInput; id?: string }) => api.saveTrade(input, id),
      onSuccess: refresh,
    }),
    remove: useMutation({ mutationFn: api.deleteTrade, onSuccess: refresh }),
    addImage: useMutation({
      mutationFn: ({ id, file }: { id: string; file: File }) => api.addImage(id, file),
      onSuccess: refresh,
    }),
    removeImage: useMutation({
      mutationFn: ({ id, imageId }: { id: string; imageId: string }) => api.deleteImage(id, imageId),
      onSuccess: refresh,
    }),
  };
}

export function useImageBlob(tradeId: string, imageId: string) {
  const { user } = useSession();
  return useQuery({
    queryKey: ['journal-image', user?.id, imageId], // not under 'journal': saving must not refetch images
    queryFn: ({ signal }) => api.getImage(tradeId, imageId, signal),
    enabled: Boolean(user),
    staleTime: Infinity,
  });
}
