import { apiFetch } from '@/shared/lib/http-client';
import { accountSchema, fillSchema, type OrderInput } from '../types';

export const getAccount = (signal?: AbortSignal) => apiFetch('/paper', { schema: accountSchema, signal });

export const placeOrder = (input: OrderInput) =>
  apiFetch('/paper/orders', { method: 'POST', body: input, schema: fillSchema });

export const resetAccount = (): Promise<void> => apiFetch('/paper/reset', { method: 'POST' });
