import { apiFetch } from '@/shared/lib/http-client';
import { savedFilterSchema, savedFiltersSchema, type Criteria } from '../types';

export const getFilters = (signal?: AbortSignal) =>
  apiFetch('/screener/filters', { schema: savedFiltersSchema, signal });

export const saveFilter = (input: { name: string; criteria: Criteria }) =>
  apiFetch('/screener/filters', { method: 'POST', body: input, schema: savedFilterSchema });

export const deleteFilter = (id: string): Promise<void> =>
  apiFetch(`/screener/filters/${encodeURIComponent(id)}`, { method: 'DELETE' });
