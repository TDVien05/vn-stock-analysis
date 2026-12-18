import { API_BASE_PATH } from '@/config/env';

export type StreamStatus = 'connecting' | 'live' | 'offline';

/**
 * Opens a Server-Sent Events stream on the backend API (CLAUDE.md: realtime goes through this client).
 * EventSource reconnects by itself; `onStatus` reports the link state. Returns a function that closes
 * the stream: call it when the component unmounts.
 */
export function openEventStream(
  path: string,
  handlers: Record<string, (data: string) => void>,
  onStatus?: (status: StreamStatus) => void,
): () => void {
  const es = new EventSource(`${API_BASE_PATH}${path}`);
  es.onopen = () => onStatus?.('live');
  es.onerror = () => onStatus?.(es.readyState === EventSource.CLOSED ? 'offline' : 'connecting');
  for (const [name, handle] of Object.entries(handlers)) {
    es.addEventListener(name, (e) => handle((e as MessageEvent<string>).data));
  }
  return () => es.close();
}
