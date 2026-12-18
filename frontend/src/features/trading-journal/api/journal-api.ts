import { z } from 'zod';
import { apiBlob, apiFetch } from '@/shared/lib/http-client';
import { journalSchema, reviewSchema, tradeSchema, type Filters, type Journal, type TradeInput } from '../types';

// The journal is private: every call carries the access token.

const id = encodeURIComponent;

export function getJournal(f: Filters, signal?: AbortSignal): Promise<Journal> {
  const q = new URLSearchParams(Object.entries(f).filter(([, v]) => v !== '')).toString();
  return apiFetch(`/journal${q ? `?${q}` : ''}`, { schema: journalSchema, signal });
}

export function saveTrade(input: TradeInput, tradeId?: string) {
  return apiFetch(tradeId ? `/journal/trades/${id(tradeId)}` : '/journal/trades', {
    method: tradeId ? 'PUT' : 'POST',
    body: input,
    schema: tradeSchema,
  });
}

export function deleteTrade(tradeId: string): Promise<void> {
  return apiFetch(`/journal/trades/${id(tradeId)}`, { method: 'DELETE' });
}

export function addImage(tradeId: string, file: File) {
  const form = new FormData();
  form.set('image', file);
  return apiFetch(`/journal/trades/${id(tradeId)}/images`, {
    method: 'POST',
    body: form,
    schema: z.object({ id: z.string() }),
  });
}

export function getImage(tradeId: string, imageId: string, signal?: AbortSignal): Promise<Blob> {
  return apiBlob(`/journal/trades/${id(tradeId)}/images/${id(imageId)}`, signal);
}

export function deleteImage(tradeId: string, imageId: string): Promise<void> {
  return apiFetch(`/journal/trades/${id(tradeId)}/images/${id(imageId)}`, { method: 'DELETE' });
}

export function reviewJournal(locale: string) {
  return apiFetch('/journal/review', { method: 'POST', body: { locale }, schema: reviewSchema });
}
