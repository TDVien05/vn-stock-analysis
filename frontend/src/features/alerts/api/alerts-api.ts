import { apiFetch } from '@/shared/lib/http-client';
import { alertSchema, alertsSchema, notificationsSchema, type AlertInput } from '../types';

export const getAlerts = (signal?: AbortSignal) => apiFetch('/alerts', { schema: alertsSchema, signal });

export const createAlert = (input: AlertInput) =>
  apiFetch('/alerts', { method: 'POST', body: input, schema: alertSchema });

export const setAlertActive = ({ id, active }: { id: string; active: boolean }) =>
  apiFetch(`/alerts/${encodeURIComponent(id)}`, { method: 'PATCH', body: { active }, schema: alertSchema });

export const deleteAlert = (id: string): Promise<void> =>
  apiFetch(`/alerts/${encodeURIComponent(id)}`, { method: 'DELETE' });

export const getNotifications = (signal?: AbortSignal) =>
  apiFetch('/notifications', { schema: notificationsSchema, signal });

export const markRead = (upTo: string): Promise<void> =>
  apiFetch('/notifications/read', { method: 'POST', body: { upTo } });
