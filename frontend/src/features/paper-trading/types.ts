import { z } from 'zod';

// Virtual trading API. Money is VND, quantity is shares.

export const fillSchema = z.object({
  id: z.string(),
  symbol: z.string(),
  side: z.enum(['buy', 'sell']),
  quantity: z.number(),
  price: z.number(),
  fee: z.number(),
  tax: z.number(),
  filledAt: z.string(),
  sellableAt: z.string().nullable(),
  pnl: z.number().nullable(),
});
export type Fill = z.infer<typeof fillSchema>;

const holdingSchema = z.object({
  symbol: z.string(),
  quantity: z.number(),
  sellable: z.number(),
  avgCost: z.number(),
  cost: z.number(),
  last: z.number().nullable(),
  value: z.number().nullable(),
  unrealized: z.number().nullable(),
  unrealizedPct: z.number().nullable(),
  nextArrival: z.string().nullable(),
});

export const accountSchema = z.object({
  initialCash: z.number(),
  cash: z.number(),
  realized: z.number(),
  total: z.number().nullable(),
  pnl: z.number().nullable(),
  pnlPct: z.number().nullable(),
  holdings: z.array(holdingSchema),
  fills: z.array(fillSchema),
  market: z.object({ open: z.boolean(), phase: z.string(), nextWorkingDate: z.string() }),
  rules: z.object({ lot: z.number(), feeBps: z.number(), taxBps: z.number() }),
});
export type Account = z.infer<typeof accountSchema>;

export interface OrderInput {
  symbol: string;
  side: 'buy' | 'sell';
  quantity: number;
}
