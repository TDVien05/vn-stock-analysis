'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { openEventStream, type StreamStatus } from '@/shared/lib/sse-client';
import { mergeCandle } from '@/shared/utils/merge-candle';
import { candleEventSchema, quoteEventSchema, tradeEventSchema, type Series, type Stock } from '../types';

const TRADES_KEPT = 50;

function parse(raw: string): unknown {
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

/**
 * Realtime updates for one symbol, written straight into the query cache so only the widgets
 * showing that data re-render. Events for other symbols are ignored. Closes on unmount.
 */
export function useStockStream(symbol: string): StreamStatus {
  const qc = useQueryClient();
  const [status, setStatus] = useState<StreamStatus>('connecting');

  useEffect(
    () =>
      openEventStream(
        '/market/stream',
        {
          trade: (raw) => {
            const r = tradeEventSchema.safeParse(parse(raw));
            if (!r.success || r.data.symbol !== symbol) return;
            const { price, trade } = r.data;
            qc.setQueryData<Stock>(['stock', symbol], (old) =>
              old ? { ...old, price, trades: [trade, ...old.trades].slice(0, TRADES_KEPT) } : old,
            );
          },
          quote: (raw) => {
            const r = quoteEventSchema.safeParse(parse(raw));
            if (!r.success || r.data.symbol !== symbol) return;
            qc.setQueryData<Stock>(['stock', symbol], (old) => (old ? { ...old, quote: r.data.quote } : old));
          },
          candle: (raw) => {
            const r = candleEventSchema.safeParse(parse(raw));
            if (!r.success || r.data.symbol !== symbol || r.data.type !== 'STOCK') return;
            const { resolution, candle } = r.data;
            qc.setQueryData<Series>(['market', 'ohlc', 'STOCK', symbol, resolution], (old) =>
              old ? { ...old, candles: mergeCandle(old.candles, candle, resolution) } : old,
            );
          },
        },
        setStatus,
      ),
    [qc, symbol],
  );
  return status;
}
