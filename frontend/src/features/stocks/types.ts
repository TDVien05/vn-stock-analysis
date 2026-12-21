import { z } from 'zod';

// Shapes of GET /market/stocks[/{symbol}] and of the realtime events. Prices are passed through as
// DNSE reports them (the DNSE spec does not state the unit). Volumes and quantities are shares.

const instrumentSchema = z.object({
  name: z.string(),
  shortName: z.string(),
  marketId: z.string(),
  securityGroupId: z.string(),
  listedDate: z.string(),
  indices: z.array(z.string()),
});

const limitsSchema = z.object({
  reference: z.number(),
  ceiling: z.number(),
  floor: z.number(),
  status: z.string(),
  time: z.string(),
});

export const priceSchema = z.object({
  last: z.number(),
  quantity: z.number(),
  open: z.number(),
  high: z.number(),
  low: z.number(),
  volume: z.number(),
  value: z.number(),
  time: z.string(),
});

const levelSchema = z.object({ price: z.number(), quantity: z.number() });

export const quoteSchema = z.object({
  bids: z.array(levelSchema),
  offers: z.array(levelSchema),
  totalBid: z.number(),
  totalOffer: z.number(),
  time: z.string(),
});

export const tradeSchema = z.object({
  time: z.string(),
  price: z.number(),
  quantity: z.number(),
  side: z.string(),
});

const foreignSchema = z.object({
  buyVolume: z.number(),
  sellVolume: z.number(),
  buyValue: z.number(),
  sellValue: z.number(),
  roomLimit: z.number(),
  buyRoomLeft: z.number(),
  time: z.string(),
});

export const stockSchema = z.object({
  symbol: z.string(),
  instrument: instrumentSchema.nullable(),
  limits: limitsSchema.nullable(),
  price: priceSchema.nullable(),
  quote: quoteSchema.nullable(),
  trades: z.array(tradeSchema),
  foreign: foreignSchema.nullable(),
  previousClose: z.number().nullable().default(null),
  pending: z.boolean().default(false),
});
export type Stock = z.infer<typeof stockSchema>;
export type Limits = NonNullable<Stock['limits']>;
export type Trade = z.infer<typeof tradeSchema>;
export type Quote = z.infer<typeof quoteSchema>;

export const stocksResponseSchema = z.object({ stocks: z.array(stockSchema) });

export const tradeEventSchema = z.object({ symbol: z.string(), price: priceSchema, trade: tradeSchema });
export const quoteEventSchema = z.object({ symbol: z.string(), quote: quoteSchema });

const candleSchema = z.object({
  time: z.number(),
  open: z.number(),
  high: z.number(),
  low: z.number(),
  close: z.number(),
  volume: z.number(),
});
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

export const eventsSchema = z.object({
  symbol: z.string(),
  fetchedAt: z.string(),
  events: z.array(
    z.object({
      name: z.string(),
      exDate: z.string(),
      recordDate: z.string().nullable(),
      processDate: z.string().nullable(),
      description: z.string(),
    }),
  ),
});

export const catalogItemSchema = z.object({
  symbol: z.string(),
  name: z.string(),
  shortName: z.string(),
  marketId: z.string(),
  securityGroupId: z.string(),
  indices: z.array(z.string()),
});
export type CatalogItem = z.infer<typeof catalogItemSchema>;

export const catalogPageSchema = z.object({
  items: z.array(catalogItemSchema),
  total: z.number(),
  page: z.number(),
  pageSize: z.number(),
});
export type CatalogPage = z.infer<typeof catalogPageSchema>;

export interface CatalogParams {
  q: string;
  marketId: string;
  groupId: string;
  index: string;
  page: number;
}

export const streamingSchema = z.object({ symbols: z.array(z.string()) });

/** One line of the market board. null is "not known", never zero. Prices in thousand VND. */
const boardRowSchema = z.object({
  symbol: z.string(),
  name: z.string(),
  marketId: z.string(),
  groupId: z.string(),
  indices: z.array(z.string()),
  day: z.string(),
  price: z.number().nullable(),
  reference: z.number().nullable(),
  ceiling: z.number().nullable(),
  floor: z.number().nullable(),
  changePct: z.number().nullable(),
  volume: z.number().nullable(),
  avgValue20: z.number().nullable(),
  sector: z.string().nullable().default(null),
  marketCap: z.number().nullable().default(null),
  live: z.boolean(),
});
export type BoardRow = z.infer<typeof boardRowSchema>;

export const boardPageSchema = z.object({
  items: z.array(boardRowSchema),
  total: z.number(),
  page: z.number(),
  pageSize: z.number(),
  coverage: z.object({ withData: z.number(), listed: z.number() }),
});
export type BoardPage = z.infer<typeof boardPageSchema>;

/** What the board is filtered by; a missing key means any. Change in percent, value in VND. */
export interface BoardCriteria {
  marketId?: string;
  groupId?: string;
  index?: string;
  sector?: string;
  minPrice?: number;
  maxPrice?: number;
  minChange?: number;
  maxChange?: number;
  minVolume?: number;
  minValue?: number;
  /** VND */
  minCap?: number;
  maxCap?: number;
}

export type SortKey = 'symbol' | 'price' | 'change' | 'volume' | 'value' | 'cap';
export interface Sort {
  key: SortKey;
  desc: boolean;
}

export const companySchema = z.object({
  symbol: z.string(),
  sector: z.string().nullable(),
  sharesOutstanding: z.number().nullable(),
  leaders: z.array(z.object({ name: z.string(), position: z.string() })),
  shareholders: z.array(z.object({ name: z.string(), percent: z.number() })),
  importedAt: z.string(),
});
export type Company = z.infer<typeof companySchema>;

export const sectorsSchema = z.object({
  items: z.array(z.object({ sector: z.string(), count: z.number() })),
});

export const importResultSchema = z.object({ dryRun: z.boolean(), rows: z.number() });
export const importErrorSchema = z.object({
  rows: z.array(z.object({ line: z.number(), code: z.string() })),
  errorCount: z.number(),
});
