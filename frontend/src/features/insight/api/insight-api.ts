import { apiFetch } from '@/shared/lib/http-client';
import { analysisSchema, snapshotSchema, type Analysis, type Snapshot, type Style } from '../types';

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
