'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSession } from '@/features/auth';
import * as api from '../api/alerts-api';
import type { Notifications } from '../types';

// Keyed by user, so a second account in the same tab never sees cached data.
const listKey = (user?: string) => ['alerts', user] as const;
const inboxKey = (user?: string) => ['notifications', user] as const;

export function useAlerts() {
  const { user } = useSession();
  return useQuery({
    queryKey: listKey(user?.id),
    queryFn: ({ signal }) => api.getAlerts(signal),
    enabled: Boolean(user),
    refetchInterval: 60_000, // a price alert turns off once it fires
  });
}

export function useAlertActions() {
  const client = useQueryClient();
  const refresh = () => client.invalidateQueries({ queryKey: ['alerts'] });
  return {
    create: useMutation({ mutationFn: api.createAlert, onSuccess: refresh }),
    setActive: useMutation({ mutationFn: api.setAlertActive, onSettled: refresh }),
    remove: useMutation({ mutationFn: api.deleteAlert, onSettled: refresh }),
  };
}

/** The signed-in user's notifications, polled while the tab is visible. */
export function useNotifications() {
  const { user } = useSession();
  return useQuery({
    queryKey: inboxKey(user?.id),
    queryFn: ({ signal }) => api.getNotifications(signal),
    enabled: Boolean(user),
    refetchInterval: 30_000,
  });
}

export function useMarkRead() {
  const { user } = useSession();
  const client = useQueryClient();
  return useMutation({
    mutationFn: api.markRead,
    // Only the count: what is new stays marked as new until the next poll, so it can be read.
    onSuccess: () =>
      client.setQueryData<Notifications>(inboxKey(user?.id), (old) => old && { ...old, unread: 0 }),
  });
}
