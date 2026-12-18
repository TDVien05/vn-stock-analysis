'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { openEventStream, type StreamStatus } from '@/shared/lib/sse-client';
import { tradeEventSchema, type Stock } from '../types';

const FLUSH_MS = 250;

/**
 * Realtime prices for the board of tracked symbols. Ticks are collected and written to the list a few
 * times a second, keeping the identity of unchanged stocks, so only rows that traded re-render.
 */
export function useStockListStream(): StreamStatus {
  const qc = useQueryClient();
  const [status, setStatus] = useState<StreamStatus>('connecting');

  useEffect(() => {
    const prices = new Map<string, Stock['price']>();
    const id = setInterval(() => {
      if (prices.size === 0) return;
      const batch = new Map(prices);
      prices.clear();
      qc.setQueryData<Stock[]>(['stocks'], (old) =>
        old?.map((s) => (batch.has(s.symbol) ? { ...s, price: batch.get(s.symbol)! } : s)),
      );
    }, FLUSH_MS);
    const close = openEventStream(
      '/market/stream',
      {
        trade: (raw) => {
          let data: unknown = null;
          try {
            data = JSON.parse(raw);
          } catch {
            return;
          }
          const r = tradeEventSchema.safeParse(data);
          if (r.success) prices.set(r.data.symbol, r.data.price);
        },
      },
      setStatus,
    );
    return () => {
      clearInterval(id);
      close();
    };
  }, [qc]);
  return status;
}
