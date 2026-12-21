import { apiBlob, apiFetch } from '@/shared/lib/http-client';
import {
  analysisSchema,
  answerSchema,
  savedListSchema,
  savedReadingSchema,
  snapshotSchema,
  type Analysis,
  type Answer,
  type SavedItem,
  type SavedReading,
  type Snapshot,
  type Style,
} from '../types';

/** What a reading would be built from. Free: no AI call, no sign-in. */
export function getSnapshot(symbol: string, signal?: AbortSignal): Promise<Snapshot> {
  return apiFetch(`/insight/${encodeURIComponent(symbol)}`, { auth: false, schema: snapshotSchema, signal });
}

/** The AI reading for one style. Costs money per call, so it only runs when the user asks. */
export function analyze(
  symbol: string,
  body: { style: Style; margin: boolean; locale: string },
): Promise<Analysis> {
  return apiFetch(`/insight/${encodeURIComponent(symbol)}/analysis`, {
    method: 'POST',
    body,
    schema: analysisSchema,
  });
}

/** One question about a symbol, answered from the same numbers. Costs money per call. */
export function ask(symbol: string, body: { question: string; locale: string }): Promise<Answer> {
  return apiFetch(`/insight/${encodeURIComponent(symbol)}/ask`, {
    method: 'POST',
    body,
    schema: answerSchema,
  });
}

const id = encodeURIComponent;

/** The signed-in user's saved readings for one symbol, newest first. */
export function listSaved(symbol: string, signal?: AbortSignal): Promise<SavedItem[]> {
  return apiFetch(`/insight/saved?symbol=${id(symbol)}`, { schema: savedListSchema, signal });
}

export function getSaved(savedId: string, signal?: AbortSignal): Promise<SavedReading> {
  return apiFetch(`/insight/saved/${id(savedId)}`, { schema: savedReadingSchema, signal });
}

export function deleteSaved(savedId: string): Promise<void> {
  return apiFetch(`/insight/saved/${id(savedId)}`, { method: 'DELETE' });
}

/** Keeps the picture of the chart for a saved reading (the first one wins). */
export function uploadChart(savedId: string, png: Blob): Promise<void> {
  return apiFetch(`/insight/saved/${id(savedId)}/chart`, { method: 'PUT', body: png });
}

export function getChart(savedId: string, signal?: AbortSignal): Promise<Blob> {
  return apiBlob(`/insight/saved/${id(savedId)}/chart`, signal);
}
