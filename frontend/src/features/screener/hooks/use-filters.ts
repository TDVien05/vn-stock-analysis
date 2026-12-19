'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth';
import * as api from '../api/screener-api';

/** The signed-in user's saved filters. Keyed by user; disabled for guests. */
export function useFilters() {
  const { user } = useSession();
  return useQuery({
    queryKey: ['screener', user?.id],
    queryFn: ({ signal }) => api.getFilters(signal),
    enabled: Boolean(user),
  });
}

export function useFilterActions() {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: ['screener'] });
  return {
    save: useMutation({ mutationFn: api.saveFilter, onSuccess: refresh }),
    remove: useMutation({ mutationFn: api.deleteFilter, onSettled: refresh }),
  };
}
