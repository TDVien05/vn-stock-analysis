'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { openEventStream, type StreamStatus } from '@/shared/lib/sse-client';
import { quoteEventSchema, tradeEventSchema, type Stock } from '../types';

const TRADES_KEPT = 50;

function parse(raw: string): unknown {
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

/**
 * Realtime prices for many symbols over ONE stream (a list must not open a connection per row).
 * Events are written into each symbol's query cache, so only that row re-renders. Events for
 * symbols outside the list are ignored. Closes on unmount.
 */
export function useStocksStream(symbols: string[]): StreamStatus {
  const qc = useQueryClient();
  const [status, setStatus] = useState<StreamStatus>('connecting');
  const key = [...symbols].sort().join(',');

  useEffect(() => {
    const wanted = new Set(key ? key.split(',') : []);
    return openEventStream(
      '/market/stream',
      {
        trade: (raw) => {
          const r = tradeEventSchema.safeParse(parse(raw));
          if (!r.success || !wanted.has(r.data.symbol)) return;
          const { symbol, price, trade } = r.data;
          qc.setQueryData<Stock>(['stock', symbol], (old) =>
            old ? { ...old, price, trades: [trade, ...old.trades].slice(0, TRADES_KEPT) } : old,
          );
        },
        quote: (raw) => {
          const r = quoteEventSchema.safeParse(parse(raw));
          if (!r.success || !wanted.has(r.data.symbol)) return;
          const { symbol, quote } = r.data;
          qc.setQueryData<Stock>(['stock', symbol], (old) => (old ? { ...old, quote } : old));
        },
      },
      setStatus,
    );
  }, [qc, key]);
  return status;
}
