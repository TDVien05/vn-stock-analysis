import { z } from 'zod';

export const indexSnapshotSchema = z.object({
  name: z.string(),
  value: z.number(),
  priorValue: z.number(),
  change: z.number(),
  changePercent: z.number(),
  high: z.number(),
  low: z.number(),
  totalVolume: z.number(),
  totalValue: z.number(),
  advancers: z.number(),
  decliners: z.number(),
  unchanged: z.number(),
  ceilingCount: z.number(),
  floorCount: z.number(),
  time: z.string(),
  fetchedAt: z.string(),
});
export type IndexSnapshot = z.infer<typeof indexSnapshotSchema>;

export const candleSchema = z.object({
  time: z.number(),
  open: z.number(),
  high: z.number(),
  low: z.number(),
  close: z.number(),
  volume: z.number(),
});
export type Candle = z.infer<typeof candleSchema>;

/** `candle` event of GET /market/stream. */
export const candleEventSchema = z.object({
  type: z.string(),
  symbol: z.string(),
  resolution: z.string(),
  candle: candleSchema,
});

export const seriesSchema = z.object({
  type: z.string(),
  symbol: z.string(),
  resolution: z.string(),
  fetchedAt: z.string(),
  candles: z.array(candleSchema),
});
export type Series = z.infer<typeof seriesSchema>;

export const marketStatusSchema = z.object({
  open: z.boolean(),
  phase: z.enum([
    'unknown',
    'non_working',
    'pre_open',
    'opening_auction',
    'continuous',
    'lunch',
    'closing_auction',
    'halted',
    'closed',
  ]),
  workingDay: z.boolean(),
  nextWorkingDate: z.string(),
});
export type MarketStatus = z.infer<typeof marketStatusSchema>;
