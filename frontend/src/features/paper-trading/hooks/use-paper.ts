'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth';
import { ApiError } from '@/shared/lib/http-client';
import * as api from '../api/paper-api';

export function useAccount() {
  const { user } = useSession();
  return useQuery({
    // Keyed by user, so a second account in the same tab never sees cached data.
    queryKey: ['paper', user?.id],
    queryFn: ({ signal }) => api.getAccount(signal),
    enabled: Boolean(user),
    refetchInterval: 10_000, // prices and the market session move
    retry: (n, e) => !(e instanceof ApiError && e.status !== 0) && n < 2,
  });
}

export function usePaperActions() {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: ['paper'] });
  return {
    order: useMutation({ mutationFn: api.placeOrder, onSettled: refresh }),
    reset: useMutation({ mutationFn: api.resetAccount, onSuccess: refresh }),
  };
}
