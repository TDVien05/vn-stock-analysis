'use client';

import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { openEventStream, type StreamStatus } from '@/shared/lib/sse-client';
import { mergeCandle } from '@/shared/utils/merge-candle';
import { candleEventSchema, indexSnapshotSchema, type Series } from '../types';

function parse(raw: string): unknown {
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

/**
 * Subscribes to realtime market updates and writes them straight into the query cache, so only the
 * widgets showing that data re-render. Closes the stream on unmount.
 */
export function useMarketStream(): StreamStatus {
  const qc = useQueryClient();
  const [status, setStatus] = useState<StreamStatus>('connecting');

  useEffect(
    () =>
      openEventStream(
        '/market/stream',
        {
          index: (raw) => {
            const r = indexSnapshotSchema.safeParse(parse(raw));
            if (r.success) qc.setQueryData(['market', 'index', r.data.name], r.data);
          },
          candle: (raw) => {
            const r = candleEventSchema.safeParse(parse(raw));
            if (!r.success) return;
            const { type, symbol, resolution, candle } = r.data;
            qc.setQueryData<Series>(['market', 'ohlc', type, symbol, resolution], (old) =>
              old ? { ...old, candles: mergeCandle(old.candles, candle, resolution) } : old,
            );
          },
        },
        setStatus,
      ),
    [qc],
  );
  return status;
}
