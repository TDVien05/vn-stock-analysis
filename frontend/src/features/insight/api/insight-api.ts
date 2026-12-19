import { apiFetch } from '@/shared/lib/http-client';
import {
  analysisSchema,
  answerSchema,
  snapshotSchema,
  type Analysis,
  type Answer,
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
