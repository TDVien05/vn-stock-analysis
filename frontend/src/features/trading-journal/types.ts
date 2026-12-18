import { z } from 'zod';

// Shapes of the journal API. Money is VND, quantity is shares.

export const EMOTIONS = ['calm', 'confident', 'fomo', 'fear', 'greed', 'impatient'] as const;

export const tradeSchema = z.object({
  id: z.string(),
  symbol: z.string(),
  side: z.enum(['buy', 'sell']),
  date: z.string(),
  price: z.number(),
  quantity: z.number(),
  fee: z.number(),
  tax: z.number(),
  reason: z.string(),
  takeProfit: z.number().nullable(),
  stopLoss: z.number().nullable(),
  emotion: z.string(),
  tags: z.array(z.string()),
  review: z.string(),
  images: z.array(z.object({ id: z.string(), contentType: z.string(), size: z.number() })),
  pnl: z.number().nullable().default(null),
  pnlPct: z.number().nullable().default(null),
});
export type Trade = z.infer<typeof tradeSchema>;

const holdingSchema = z.object({
  symbol: z.string(),
  quantity: z.number(),
  cost: z.number(),
  avgCost: z.number(),
  last: z.number().nullable(),
  value: z.number().nullable(),
  unrealized: z.number().nullable(),
  unrealizedPct: z.number().nullable(),
});

const resultSchema = z.object({ symbol: z.string(), date: z.string(), pnl: z.number() }).nullable();

const statsSchema = z.object({
  count: z.number(),
  wins: z.number(),
  losses: z.number(),
  total: z.number(),
  winRate: z.number().nullable(),
  average: z.number().nullable(),
  avgWin: z.number().nullable(),
  avgLoss: z.number().nullable(),
  best: resultSchema,
  worst: resultSchema,
});

export const journalSchema = z.object({
  trades: z.array(tradeSchema),
  holdings: z.array(holdingSchema),
  stats: statsSchema,
  byTag: z.array(statsSchema.extend({ tag: z.string() })),
  monthly: z.array(z.object({ month: z.string(), pnl: z.number() })),
  tags: z.array(z.string()),
  symbols: z.array(z.string()),
});
export type Journal = z.infer<typeof journalSchema>;

export const reviewSchema = z.object({ text: z.string(), model: z.string(), trades: z.number() });

export interface Filters {
  symbol: string;
  tag: string;
  from: string;
  to: string;
}

export interface TradeInput {
  symbol: string;
  side: 'buy' | 'sell';
  date: string;
  price: number;
  quantity: number;
  fee: number;
  tax: number;
  reason: string;
  takeProfit: number | null;
  stopLoss: number | null;
  emotion: string;
  tags: string[];
  review: string;
}

export const importResultSchema = z.object({ rows: z.number(), added: z.number(), duplicates: z.number() });

export const importErrorSchema = z.object({
  rows: z.array(z.object({ line: z.number(), code: z.string() })),
  errorCount: z.number(),
});
